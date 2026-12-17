package gen_api

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"ginskeleton/app/global/variable"
	usersmodel "ginskeleton/app/model/users"
	userstoken "ginskeleton/app/service/users/token"
)

// SampleResult 采样结果
type SampleResult struct {
	Source string // 真实采样（时间）/ 统一模板（写操作接口，未真实执行）/ 未采样（原因）
	Raw    string // 原始出参 json 文本（已完成列表截断）
}

// EnsureSampleToken 获取（或复用）采样 token
func EnsureSampleToken(cfg *DocsApiConfig) (string, error) {
	if token, ok := LoadSampleToken(); ok {
		return token, nil
	}
	// 进程内复用现有登录函数链签发 token
	userModel := usersmodel.CreateUserFactory("").Login(cfg.SampleUser, cfg.SamplePass)
	if userModel == nil {
		return "", fmt.Errorf("采样账号登录失败，请检查 config/docs_api.yml 的 Sample.UserName/Password")
	}
	tokenFactory := userstoken.CreateUserFactory()
	token, err := tokenFactory.GenerateToken(userModel.Id, userModel.UserName, userModel.Phone, variable.ConfigYml.GetInt64("Token.JwtTokenCreatedExpireAt"))
	if err != nil {
		return "", fmt.Errorf("采样 token 生成失败: %w", err)
	}
	if !tokenFactory.RecordLoginToken(token, "127.0.0.1") {
		return "", fmt.Errorf("采样 token 登记失败")
	}
	SaveSampleToken(token)
	return token, nil
}

// SampleRoute 对单个接口采样（仅 GET 真实请求；grpc 入口不采样）
func SampleRoute(cfg *DocsApiConfig, entry string, route RouteInfo, params *ApiParams, token string) *SampleResult {
	if route.Method != "GET" {
		return &SampleResult{Source: "统一模板（写操作接口，未真实执行）", Raw: `{"code":200,"data":"","msg":"Success"}`}
	}
	if entry == "grpc" {
		return &SampleResult{Source: "统一模板（grpc 方法不采样）", Raw: `{"code":200,"data":"","msg":"Success"}`}
	}
	if cfg.SampleIsOpen != 1 {
		return &SampleResult{Source: "未采样（采样开关 Sample.IsOpen 未开启）", Raw: ""}
	}
	// 必填参数检查
	if params != nil && params.Note == "" {
		for _, f := range flattenParamFields(params.Fields) {
			if f.Required && isEmptyExample(f.Example) {
				return &SampleResult{Source: "未采样（必填参数 " + f.Name + " 缺少可用值，可在 config/docs_api.yml 的 Params 中覆盖）", Raw: ""}
			}
		}
	}

	// 构造查询参数
	q := url.Values{}
	if params != nil {
		for _, f := range flattenParamFields(params.Fields) {
			if f.Children != nil {
				continue // 嵌套结构不参与 query 提交
			}
			if v := exampleToString(f.Example); v != "" {
				q.Set(f.Name, v)
			}
		}
	}
	// 叠加覆盖入参
	if ov, ok := cfg.OverrideParams[strings.ToLower(route.Path)]; ok {
		for k, v := range ov {
			q.Set(k, fmt.Sprintf("%v", v))
		}
	}

	// 按入口选择服务端口：web → HttpServer.Web.Port；api → HttpServer.Api.Port
	portKey := "HttpServer.Web.Port"
	if entry == "api" {
		portKey = "HttpServer.Api.Port"
	}
	basePort := variable.ConfigYml.GetString(portKey)
	baseURL := "http://127.0.0.1" + strings.TrimSuffix(basePort, "/")
	fullURL := baseURL + route.Path
	if len(q) > 0 {
		fullURL += "?" + q.Encode()
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return &SampleResult{Source: "未采样（请求构造失败: " + err.Error() + "）", Raw: ""}
	}
	if route.NeedToken && token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	// 最多尝试 2 次：首次遇到 405 提示用户授权并等待，授权后重试一次
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := client.Do(req)
		if err != nil {
			return &SampleResult{Source: "未采样（web 服务未启动或请求失败）", Raw: ""}
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return &SampleResult{Source: "未采样（响应读取失败）", Raw: ""}
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return &SampleResult{Source: "未采样（token 无效，请删除 config/docs_api.yml 中的 Token 后重试）", Raw: ""}
		}
		if resp.StatusCode == http.StatusMethodNotAllowed {
			if attempt == 0 {
				waitForAuthorization(route.Path)
				continue
			}
			return &SampleResult{Source: "未采样（采样账号无该接口 casbin 权限 HTTP 405，请完成授权后重新生成）", Raw: ""}
		}
		if resp.StatusCode != http.StatusOK {
			return &SampleResult{Source: fmt.Sprintf("未采样（HTTP %d，参数校验或业务失败）", resp.StatusCode), Raw: ""}
		}
		// 校验 json 并截断列表：数组数据只保留 1 条示例
		raw, err := truncateListJSON(body, 1)
		if err != nil {
			return &SampleResult{Source: "未采样（响应不是合法 json）", Raw: ""}
		}
		return &SampleResult{
			Source: "真实采样（" + time.Now().Format("2006-01-02 15:04:05") + "）",
			Raw:    raw,
		}
	}
	return &SampleResult{Source: "未采样（采样账号无该接口 casbin 权限 HTTP 405）", Raw: ""}
}

// waitForAuthorization 接口无权限时的交互提示：
// 新开发的接口默认不会授权给任何账号，需要 admin 登录系统通过授权菜单先授权。
// 等待 120 秒：授权完成后按回车键继续重试；如果没有任何操作（含 stdin 不可用）则中断执行。
func waitForAuthorization(path string) {
	fmt.Printf("\n[gen-api] 接口 %s 返回 HTTP 405：采样账号没有该接口权限。\n", path)
	fmt.Println("[gen-api] 新开发的接口默认不会授权给任何账号，请用 admin 账号登录系统，通过授权菜单为采样账号授权该接口。")
	fmt.Println("[gen-api] 程序将等待 120 秒：完成授权后请按回车键继续重试；如果没有任何操作将自动中断执行。")
	ch := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			ch <- scanner.Text()
		} else {
			close(ch) // stdin 不可用（如 MCP 子进程）或已关闭
		}
	}()
	select {
	case _, ok := <-ch:
		if !ok {
			fmt.Println("[gen-api] 检测到无交互终端且未授权，中断执行。请完成授权后重新执行 gen-api。")
			os.Exit(1)
		}
		fmt.Println("[gen-api] 收到用户操作，重试采样……")
	case <-time.After(120 * time.Second):
		fmt.Println("[gen-api] 等待 120 秒内没有任何操作，中断执行。请完成授权后重新执行 gen-api。")
		os.Exit(1)
	}
}

// truncateListJSON 解析出参，data.data 数组只保留前 keep 条
func truncateListJSON(body []byte, keep int) (string, error) {
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.UseNumber()
	var root interface{}
	if err := dec.Decode(&root); err != nil {
		return "", err
	}
	trimmed := trimListNode(root, "", keep)
	out, err := json.MarshalIndent(trimmed, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func trimListNode(node interface{}, path string, keep int) interface{} {
	switch v := node.(type) {
	case map[string]interface{}:
		res := map[string]interface{}{}
		for k, val := range v {
			res[k] = trimListNode(val, joinJSONPath(path, k), keep)
		}
		return res
	case []interface{}:
		if path == "data.data" && len(v) > keep {
			res := make([]interface{}, 0, keep)
			for _, item := range v[:keep] {
				res = append(res, trimListNode(item, path, keep))
			}
			return append(res, map[string]interface{}{"__list_truncated__": "数组数据仅保留 1 条示例"})
		}
		res := make([]interface{}, 0, len(v))
		for _, item := range v {
			res = append(res, trimListNode(item, path, keep))
		}
		return res
	default:
		return node
	}
}

// flattenParamFields 平铺全部字段（不含嵌套子字段）
func flattenParamFields(fields []ParamField) []ParamField {
	var res []ParamField
	for _, f := range fields {
		if f.Children == nil {
			res = append(res, f)
		}
	}
	return res
}

func isEmptyExample(v interface{}) bool {
	if v == nil {
		return true
	}
	if s, ok := v.(string); ok {
		return s == ""
	}
	return false
}

func exampleToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case int:
		return fmt.Sprintf("%d", s)
	case float64:
		return fmt.Sprintf("%v", s)
	case bool:
		return fmt.Sprintf("%v", s)
	}
	return fmt.Sprintf("%v", v)
}

func joinJSONPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
