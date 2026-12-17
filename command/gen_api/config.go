package gen_api

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"ginskeleton/app/global/variable"
	"ginskeleton/app/utils/yml_config"
)

// OutputExample 固定出参格式示例（适用于出参动态变化或非普通 HTTP JSON 响应的接口，如验证码、WebSocket）
type OutputExample struct {
	Note string // 示例说明（展示在出参代码块下方）
	Json string // JSON 出参示例（渲染时自动补充字段含义注释）
	Text string // 出参补充说明（可选，如非 JSON 响应说明）
}

// DocsApiConfig 对应 config/docs_api.yml
type DocsApiConfig struct {
	ProjectKey     string
	ProjectDesc    string
	McpName        string // 对外名称 = McpName + "-mcp-api"
	SampleIsOpen   int64
	SampleUser     string
	SamplePass     string
	OverrideParams map[string]map[string]interface{}
	OutputExamples map[string]OutputExample
}

// LoadDocsApiConfig 读取配置文件（命令自行读取，不依赖 bootstrap 注册）
func LoadDocsApiConfig() *DocsApiConfig {
	yml := yml_config.CreateYamlFactory("docs_api")
	c := &DocsApiConfig{
		ProjectKey:     strings.TrimSpace(yml.GetString("Project.Key")),
		ProjectDesc:    strings.TrimSpace(yml.GetString("Project.Description")),
		McpName:        strings.TrimSpace(yml.GetString("Mcp.Name")),
		SampleIsOpen:   yml.GetInt64("Sample.IsOpen"),
		SampleUser:     strings.TrimSpace(yml.GetString("Sample.UserName")),
		SamplePass:     yml.GetString("Sample.Password"),
		OverrideParams: map[string]map[string]interface{}{},
		OutputExamples: map[string]OutputExample{},
	}
	if c.ProjectKey == "" {
		c.ProjectKey = filepath.Base(variable.BasePath)
	}
	if c.McpName == "" {
		c.McpName = c.ProjectKey
	}
	// 覆盖入参（viper 会将键统一转为小写，这里统一按小写路径匹配）
	params := yml.Get("Params")
	if m, ok := params.(map[string]interface{}); ok {
		for path, v := range m {
			if sub, ok := v.(map[string]interface{}); ok {
				c.OverrideParams[strings.ToLower(path)] = sub
			}
		}
	}
	// 固定出参格式示例（同样按小写路径匹配）
	examples := yml.Get("OutputExamples")
	if m, ok := examples.(map[string]interface{}); ok {
		for path, v := range m {
			sub, ok := v.(map[string]interface{})
			if !ok {
				continue
			}
			c.OutputExamples[strings.ToLower(path)] = OutputExample{
				Note: configMapString(sub, "note"),
				Json: configMapString(sub, "json"),
				Text: configMapString(sub, "text"),
			}
		}
	}
	return c
}

// configMapString 读取嵌套配置中的字符串值（viper 读取后键名为小写）
func configMapString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok && v != nil {
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
	return ""
}

// docsApiYmlPath 返回 config/docs_api.yml 绝对路径
func docsApiYmlPath() string {
	return filepath.Join(variable.BasePath, "config", "docs_api.yml")
}

// LoadSampleToken 读取已缓存的采样 token，未过期（7 小时内）则直接复用
func LoadSampleToken() (string, bool) {
	yml := yml_config.CreateYamlFactory("docs_api")
	token := strings.TrimSpace(yml.GetString("Sample.Token"))
	createdAt := strings.TrimSpace(yml.GetString("Sample.TokenCreatedAt"))
	if token == "" || createdAt == "" {
		return "", false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", createdAt, time.Local)
	if err != nil {
		return "", false
	}
	// 超过 7 小时重新签发（token 有效期 8 小时）
	if time.Since(t) > 7*time.Hour {
		return "", false
	}
	return token, true
}

// SaveSampleToken 将采样 token 与生成时间点写回 config/docs_api.yml（按行替换，保留文件其余内容与注释）
func SaveSampleToken(token string) {
	path := docsApiYmlPath()
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("[gen-api] 提示：写回采样 token 失败：", err.Error())
		return
	}
	content := string(data)
	now := time.Now().Format("2006-01-02 15:04:05")
	// 匹配可能带行尾注释的 Token 行，替换时保留注释
	tokenRe := regexp.MustCompile(`(?m)^(\s*Token:\s*)("[^"]*")?(\s*#.*)?$`)
	timeRe := regexp.MustCompile(`(?m)^(\s*TokenCreatedAt:\s*)("[^"]*")?(\s*#.*)?$`)
	if tokenRe.MatchString(content) {
		content = tokenRe.ReplaceAllString(content, "${1}\""+token+"\"${3}")
	} else {
		content += "\n  Token: \"" + token + "\"\n"
	}
	if timeRe.MatchString(content) {
		content = timeRe.ReplaceAllString(content, "${1}\""+now+"\"${3}")
	} else {
		content += "  TokenCreatedAt: \"" + now + "\"\n"
	}
	if err := os.WriteFile(path, []byte(content), 0666); err != nil {
		fmt.Println("[gen-api] 提示：写回采样 token 失败：", err.Error())
	}
}
