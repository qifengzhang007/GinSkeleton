// docs-api-mcp：面向 Trae 的接口文档 MCP 服务（独立 go module，不 import 后端项目任何包）
// 项目编译命令：  go  build  -o  docs-api-mcp.exe  -ldflags "-w -s"  -trimpath   ./main.go

// 提供 4 个工具：
//   - gen_api                    生成接口文档（子进程执行后端项目的 gen-api 命令，属写操作）
//   - get_groups                 查询全部路由组概要
//   - get_frontend_apis_by_group 按路由组生成前端 axios 接口代码
//   - query_api                  按项目入口 + 接口路径关键词查询单个接口的入参、出参文档
//
// 启动参数：
//
//	--docs-dir  后端项目 docs-api 目录绝对路径（必填）
//	--go        go 可执行文件绝对路径（可选，未传则从 PATH 查找）
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// manifest.json 对应的本地结构（只读取关心的字段）
type manifestApi struct {
	Title  string `json:"title"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Anchor string `json:"anchor"`
}

type manifestGroup struct {
	Name         string        `json:"name"`
	Comment      string        `json:"comment"`
	File         string        `json:"file"`
	ApiCount     int           `json:"api_count"`
	GeneratedAt  string        `json:"generated_at"`
	Sampled      int           `json:"sampled"`
	NotSampled   int           `json:"not_sampled"`
	PendingCount int           `json:"pending_count"`
	Apis         []manifestApi `json:"apis"`
}

type pendingField struct {
	Path  string `json:"path"`
	Field string `json:"field"`
}

type manifest struct {
	ProjectKey  string          `json:"project_key"`
	Description string          `json:"description"`
	McpName     string          `json:"mcp_name"`
	GeneratedAt string          `json:"generated_at"`
	Groups      []manifestGroup `json:"groups"`
	Pending     []pendingField  `json:"pending_fields"`
}

var (
	docsDir string
	goExe   string
)

func main() {
	flag.StringVar(&docsDir, "docs-dir", "", "后端项目 docs-api 目录绝对路径（必填）")
	flag.StringVar(&goExe, "go", "", "go 可执行文件绝对路径（可选，默认从 PATH 查找）")
	flag.Parse()

	if docsDir == "" {
		fmt.Fprintln(os.Stderr, "缺少 --docs-dir 参数（指向后端项目 docs-api 目录）")
		os.Exit(1)
	}
	if goExe == "" {
		if p, err := exec.LookPath("go"); err == nil {
			goExe = p
		} else {
			fmt.Fprintln(os.Stderr, "未找到 go 可执行文件，请通过 --go 显式指定")
			os.Exit(1)
		}
	}

	server := mcp.NewServer(&mcp.Implementation{Name: filepath.Base(docsDir) + "-mcp", Version: "v1.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gen_api",
		Description: "生成（或重新生成）后端接口文档。入参 entry：入口类型 web/api/grpc（可选，默认 web，不确定时先与用户确认）；groups：路由组名称，多个用英文逗号拼接，或 all 表示全部。属写操作：会更新 docs-api/<entry>/ 下的文档文件。",
	}, handleGenApi)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_groups",
		Description: "列出接口文档中的全部路由组：名称、中文说明、接口数量，以及数据生成时间。入参 entry：入口类型 web/api/grpc（可选，默认 web）。",
	}, handleGetGroups)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_frontend_apis_by_group",
		Description: "按路由组生成前端 axios 接口代码（可直接复制为前端 api 文件）。入参 entry：入口可选值- `web`、`api`（默认 web）；group：路由组名称，如 leave_request。返回 import 头 + 每个接口的 export 函数，路径已去掉后端 /admin 前缀。",
	}, handleGetFrontendApisByGroup)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "query_api",
		Description: "查询单个接口的入参、出参文档。入参 entry：项目入口可选值- `web`、`api`（默认 web）；api：前端请求的接口地址关键词，即前端请求路径，如 `/system_menu/edit` 或 `/system_menu/get_by_fid` 。前端接口文件中可加注释提示 AI 调用本工具查询接口详情。",
	}, handleQueryApi)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, "MCP 服务异常退出:", err.Error())
		os.Exit(1)
	}
}

// backendRoot 由 docs-dir 的上级目录得到后端项目根目录
func backendRoot() string {
	return filepath.Dir(docsDir)
}

func loadManifest(entry string) (*manifest, error) {
	data, err := os.ReadFile(filepath.Join(docsDir, entry, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("读取 manifest.json 失败: %w（请先调用 gen_api 为该入口生成文档）", err)
	}
	m := &manifest{}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, fmt.Errorf("解析 manifest.json 失败: %w", err)
	}
	return m, nil
}

// normalizeEntry 校验并归一化入口类型，默认 web
func normalizeEntry(entry string) (string, error) {
	entry = strings.ToLower(strings.TrimSpace(entry))
	if entry == "" {
		return "web", nil
	}
	if entry != "web" && entry != "api" && entry != "grpc" {
		return "", fmt.Errorf("entry 只允许 web、api、grpc（默认 web），收到: %q", entry)
	}
	return entry, nil
}

// staleHint 比较 routers/<entry>.go 修改时间与文档生成时间，过期则返回提示
func staleHint(entry string) string {
	webGo := filepath.Join(backendRoot(), "routers", entry+".go")
	info, err := os.Stat(webGo)
	if err != nil {
		return ""
	}
	m, err := loadManifest(entry)
	if err != nil || m.GeneratedAt == "" {
		return ""
	}
	genAt, err := time.ParseInLocation("2006-01-02 15:04:05", m.GeneratedAt, time.Local)
	if err != nil {
		return ""
	}
	if info.ModTime().After(genAt) {
		return "⚠ 接口文档可能过期（routers/" + entry + ".go 在文档生成之后有修改），请调用 gen_api 重新生成。"
	}
	return ""
}

// ---------- 工具 1：gen_api ----------

// entryPtr 归一化可选 entry（jsonschema 中为可选字段，缺省默认 web）
func entryPtr(p *string) (string, error) {
	if p == nil {
		return "web", nil
	}
	return normalizeEntry(*p)
}

type genApiIn struct {
	Entry  *string `json:"entry,omitempty" jsonschema:"入口类型：web/api/grpc（可选，默认 web；用户未明确时先询问）"`
	Groups string  `json:"groups" jsonschema:"路由组名称，多个用英文逗号拼接，或 all 表示全部（必填）"`
}

var groupsArgRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-,\s]+$`)

func handleGenApi(ctx context.Context, req *mcp.CallToolRequest, in genApiIn) (*mcp.CallToolResult, any, error) {
	entry, err := entryPtr(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	groups := strings.TrimSpace(in.Groups)
	if groups == "" {
		return nil, nil, fmt.Errorf("groups 必填：路由组名称（多个用英文逗号拼接）或 all")
	}
	if !groupsArgRegex.MatchString(groups) {
		return nil, nil, fmt.Errorf("groups 含不合法字符，只允许字母、数字、下划线、中划线、逗号与空白")
	}

	// 子进程执行 gen-api，超时 5 分钟
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	cmdArgs := []string{"run", "./cmd/cli", "gen-api", entry, groups}
	cmd := exec.CommandContext(runCtx, goExe, cmdArgs...)
	cmd.Dir = backendRoot()
	output, err := cmd.CombinedOutput()
	outText := string(output)
	if runCtx.Err() == context.DeadlineExceeded {
		return nil, nil, fmt.Errorf("gen-api 子进程执行超时（5 分钟），已终止")
	}
	if err != nil {
		tail := outText
		if len(tail) > 3000 {
			tail = tail[len(tail)-3000:]
		}
		return nil, nil, fmt.Errorf("gen-api 执行失败（%v），命令输出末尾：\n%s", err, tail)
	}

	// 读取 manifest 汇总生成结果
	var sb strings.Builder
	fmt.Fprintf(&sb, "【执行状态】成功（入口：%s）\n\n", entry)
	m, mErr := loadManifest(entry)
	if mErr != nil {
		fmt.Fprintf(&sb, "生成结果摘要读取失败：%v\n", mErr)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
	}

	// 仅汇总本次涉及的路由组
	var targets []string
	for _, g := range strings.Split(groups, ",") {
		g = strings.TrimSpace(g)
		if g == "" {
			continue
		}
		if g == "all" || g == "ALL" || g == "All" {
			targets = nil
			break
		}
		targets = append(targets, g)
	}

	sb.WriteString("【生成结果摘要】\n")
	var pendingInTargets []pendingField
	targetSet := map[string]bool{}
	for _, t := range targets {
		targetSet[t] = true
	}
	for _, grp := range m.Groups {
		if len(targetSet) > 0 && !targetSet[grp.Name] {
			continue
		}
		sb.WriteString(fmt.Sprintf("- %s %s：接口 %d 个，真实采样 %d，未采样 %d，待补充字段 %d，文档：%s\n",
			grp.Name, grp.Comment, grp.ApiCount, grp.Sampled, grp.NotSampled, grp.PendingCount,
			filepath.Join(docsDir, entry, grp.File)))
	}
	for _, p := range m.Pending {
		if len(targetSet) == 0 || targetSet[groupOfPath(p.Path)] {
			pendingInTargets = append(pendingInTargets, p)
		}
	}

	sb.WriteString("\n【待补充字段清单】\n")
	if len(pendingInTargets) == 0 {
		sb.WriteString("无（该范围出参字段含义已完整）\n")
	} else {
		for _, p := range pendingInTargets {
			sb.WriteString(fmt.Sprintf("- 接口 %s 字段 %s\n", p.Path, p.Field))
		}
	}

	sb.WriteString("\n【下一步指令】\n")
	if len(pendingInTargets) > 0 {
		fmt.Fprintf(&sb, "请通过 mcp dbx 连接本地开发 mysql（数据库名以 config/gorm_v2.yml 为准），结合各接口的出参字段名与所在业务模块，从数据库表字段注释提取核心含义（枚举字段列出枚举值）；结果写入 docs-api/%s/field-notes.yml 后再次调用 gen_api 重新生成。只读取数据库，不修改任何数据与后端业务代码。\n", entry)
	} else {
		sb.WriteString("该路由组接口文档已完整，前端可通过 query_api 查询。\n")
	}
	if hint := staleHint(entry); hint != "" {
		fmt.Fprintf(&sb, "\n%s\n", hint)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}

func groupOfPath(apiPath string) string {
	trimmed := strings.Trim(apiPath, "/")
	if trimmed == "" {
		return "root"
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) >= 2 {
		// /admin/<group>/<action> → <group>；根路径 → 首段
		if parts[0] == "admin" && len(parts) >= 3 {
			return parts[1]
		}
		return parts[0]
	}
	return parts[0]
}

// ---------- 工具 2：get_groups ----------

type getGroupsIn struct {
	Entry *string `json:"entry,omitempty" jsonschema:"入口类型：web/api/grpc（可选，默认 web）"`
}

func handleGetGroups(ctx context.Context, req *mcp.CallToolRequest, in getGroupsIn) (*mcp.CallToolResult, any, error) {
	entry, err := entryPtr(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	m, err := loadManifest(entry)
	if err != nil {
		return nil, nil, err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "project_key：%s（入口：%s）\n", m.ProjectKey, entry)
	fmt.Fprintf(&sb, "MCP 名称：%s\n", m.McpName)
	fmt.Fprintf(&sb, "数据生成时间：%s\n", m.GeneratedAt)
	if hint := staleHint(entry); hint != "" {
		fmt.Fprintf(&sb, "%s\n", hint)
	}
	sb.WriteString(fmt.Sprintf("\n共 %d 个路由组（按采集顺序）：\n", len(m.Groups)))
	for i, grp := range m.Groups {
		sb.WriteString(fmt.Sprintf("%d. %s %s（接口 %d 个，生成时间 %s）\n",
			i+1, grp.Name, grp.Comment, grp.ApiCount, grp.GeneratedAt))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}

// ---------- 工具 3：query_api ----------

type queryApiIn struct {
	Entry string `json:"entry" jsonschema:"项目入口：web/api/grpc（必填）"`
	Api   string `json:"api" jsonschema:"具体接口关键词，即前端请求路径，如 /system_menu/edit 或 system_menu/get_by_fid（必填）"`
}

type matchedApi struct {
	grp manifestGroup
	api manifestApi
}

// matchApis 按关键词匹配接口：优先精确匹配（路径相等或以 /关键词 结尾，
// 因此前端路径 /system_menu/edit 可命中实际路由 /admin/system_menu/edit），
// 无精确结果时退化为包含匹配（支持模糊关键词）。
func matchApis(m *manifest, keyword string) []matchedApi {
	kw := strings.ToLower(strings.Trim(strings.TrimSpace(keyword), "/"))
	// 防御：若关键词误带了 ? 追加的查询参数，截掉后再匹配
	if i := strings.IndexByte(kw, '?'); i >= 0 {
		kw = strings.TrimRight(kw[:i], "/")
	}
	var exact, partial []matchedApi
	for _, grp := range m.Groups {
		for _, api := range grp.Apis {
			p := strings.ToLower(strings.Trim(api.Path, "/"))
			ma := matchedApi{grp: grp, api: api}
			switch {
			case p == kw || strings.HasSuffix(p, "/"+kw):
				exact = append(exact, ma)
			case strings.Contains(p, kw):
				partial = append(partial, ma)
			}
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return partial
}

// extractApiSection 按锚点从路由组文档中截取单个接口的文档片段
// （从该接口锚点行到下一个锚点行或文件结尾）
func extractApiSection(data string, anchor string) (string, bool) {
	startMark := `<a id="` + anchor + `"></a>`
	start := strings.Index(data, startMark)
	if start < 0 {
		return "", false
	}
	end := strings.Index(data[start:], "\n<a id=\"")
	if end < 0 {
		end = len(data) - start
	}
	return strings.TrimRight(data[start:start+end], "\r\n \t"), true
}

func handleQueryApi(ctx context.Context, req *mcp.CallToolRequest, in queryApiIn) (*mcp.CallToolResult, any, error) {
	entry, err := normalizeEntry(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(in.Entry) == "" {
		return nil, nil, fmt.Errorf("entry 必填：项目入口，只允许 web、api、grpc")
	}
	api := strings.TrimSpace(in.Api)
	if api == "" {
		return nil, nil, fmt.Errorf("api 必填：具体接口关键词，如 /system_menu/edit")
	}
	m, err := loadManifest(entry)
	if err != nil {
		return nil, nil, err
	}

	matches := matchApis(m, api)
	if len(matches) == 0 {
		// 未命中：列出全部接口路径，提示核实关键词或调用 gen_api
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("未在入口 %s 中找到匹配 %q 的接口。\n\n全部可用接口路径（路由组【路径】：\n", entry, api))
		for _, grp := range m.Groups {
			paths := make([]string, 0, len(grp.Apis))
			for _, a := range grp.Apis {
				paths = append(paths, a.Path)
			}
			sort.Strings(paths)
			sb.WriteString(fmt.Sprintf("- %s %s：%s\n", grp.Name, grp.Comment, strings.Join(paths, "、")))
		}
		sb.WriteString("\n请核实接口关键词后重试；若文档尚未生成，可调用 gen_api 生成。")
		return nil, nil, fmt.Errorf("%s", sb.String())
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("project_key：%s（入口：%s）\n", m.ProjectKey, entry))
	fmt.Fprintf(&sb, "数据生成时间：%s\n", m.GeneratedAt)
	if hint := staleHint(entry); hint != "" {
		fmt.Fprintf(&sb, "%s\n", hint)
	}
	sb.WriteString(fmt.Sprintf("匹配到 %d 个接口：\n", len(matches)))
	for _, mt := range matches {
		data, err := os.ReadFile(filepath.Join(docsDir, entry, mt.grp.File))
		if err != nil {
			sb.WriteString(fmt.Sprintf("\n===== %s%s =====\n文档读取失败：%v（可调用 gen_api 重新生成）\n", mt.grp.Name, mt.api.Path, err))
			continue
		}
		section, ok := extractApiSection(string(data), mt.api.Anchor)
		if !ok {
			sb.WriteString(fmt.Sprintf("\n===== %s%s =====\n文档片段定位失败（锚点缺失），可调用 gen_api 重新生成\n", mt.grp.Name, mt.api.Path))
			continue
		}
		sb.WriteString(fmt.Sprintf("\n===== 路由组：%s，接口：%s =====\n\n%s\n", mt.grp.Name, mt.api.Path, section))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}

// ---------- 工具 4：get_frontend_apis_by_group ----------

type getFrontendApisIn struct {
	Entry *string `json:"entry,omitempty" jsonschema:"入口类型：web/api（可选，默认 web；grpc 无前端接口）"`
	Group string  `json:"group" jsonschema:"路由组名称，如 leave_request（必填，可先调用 get_groups 查询）"`
}

var (
	groupNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-]+$`)
	jsIdentRegex   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func handleGetFrontendApisByGroup(ctx context.Context, req *mcp.CallToolRequest, in getFrontendApisIn) (*mcp.CallToolResult, any, error) {
	entry, err := entryPtr(in.Entry)
	if err != nil {
		return nil, nil, err
	}
	if entry == "grpc" {
		return nil, nil, fmt.Errorf("entry=grpc 没有前端 axios 接口，请传 web 或 api")
	}
	group := strings.TrimSpace(in.Group)
	if group == "" {
		return nil, nil, fmt.Errorf("group 必填：路由组名称，如 leave_request（可先调用 get_groups 查询）")
	}
	if !groupNameRegex.MatchString(group) {
		return nil, nil, fmt.Errorf("group 含不合法字符，只允许字母、数字、下划线、中划线：%q", group)
	}

	m, err := loadManifest(entry)
	if err != nil {
		return nil, nil, err
	}
	var grp *manifestGroup
	names := make([]string, 0, len(m.Groups))
	for i := range m.Groups {
		names = append(names, m.Groups[i].Name)
		if strings.EqualFold(m.Groups[i].Name, group) {
			grp = &m.Groups[i]
		}
	}
	if grp == nil {
		return nil, nil, fmt.Errorf("入口 %s 下未找到路由组 %q。可用路由组：%s（可调用 get_groups 查看说明）",
			entry, group, strings.Join(names, "、"))
	}

	// 读取路由组文档，用于识别单入参接口（如 destroy 的 ids）
	docText := ""
	if data, rErr := os.ReadFile(filepath.Join(docsDir, entry, grp.File)); rErr == nil {
		docText = string(data)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("路由组：%s %s（入口：%s），共 %d 个接口\n", grp.Name, grp.Comment, entry, grp.ApiCount))
	sb.WriteString("前端请求路径已去掉后端 /admin 前缀；入参、出参详情可用 query_api 查询。\n")
	if hint := staleHint(entry); hint != "" {
		fmt.Fprintln(&sb, hint)
	}
	sb.WriteString("\n```js-api\n")
	sb.WriteString(buildFrontendApis(entry, *grp, docText))
	sb.WriteString("```\n")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: sb.String()}}}, nil, nil
}

// buildFrontendApis 生成前端 api 文件内容（import 头 + 每个接口一个 export 函数）
func buildFrontendApis(entry string, grp manifestGroup, docText string) string {
	var sb strings.Builder
	sb.WriteString("import axios from '@/libs/api_request'\n")

	used := map[string]int{}
	for _, api := range grp.Apis {
		name := jsVarName(api.Path)
		used[name]++
		if used[name] > 1 {
			name = fmt.Sprintf("%s_%d", name, used[name])
		}

		path := frontendPath(entry, api.Path)
		method := strings.ToLower(strings.TrimSpace(api.Method))
		if method == "" {
			method = "get"
		}
		comment := strings.Join(strings.Fields(api.Title), " ")
		if comment == "" {
			comment = strings.ToUpper(method)
		}

		// 单入参接口（如 destroy 只接收 ids）：函数入参直接用该字段名
		param := ""
		if section, ok := extractApiSection(docText, api.Anchor); ok {
			param = sectionSingleParam(section)
		}

		fmt.Fprintf(&sb, "\n// %s\n", comment)
		switch method {
		case "get", "head":
			fmt.Fprintf(&sb, "export const %s = (params) => {\n    return axios.%s('%s', params)\n}\n", name, method, path)
		case "delete":
			if param != "" {
				fmt.Fprintf(&sb, "export const %s = (%s) => {\n    return axios.delete('%s', { data: { %s: %s } })\n}\n", name, param, path, param, param)
			} else {
				fmt.Fprintf(&sb, "export const %s = (data) => {\n    return axios.delete('%s', { data: data })\n}\n", name, path)
			}
		default:
			if param != "" {
				fmt.Fprintf(&sb, "export const %s = (%s) => {\n    return axios.%s('%s', { %s: %s })\n}\n", name, param, method, path, param, param)
			} else {
				fmt.Fprintf(&sb, "export const %s = (data) => {\n    return axios.%s('%s', data)\n}\n", name, method, path)
			}
		}
	}
	return sb.String()
}

// jsVarName 由接口路径末段生成合法的 JS 变量名：/admin/leave_request/list → list
func jsVarName(apiPath string) string {
	trimmed := strings.Trim(apiPath, "/")
	seg := ""
	if trimmed != "" {
		parts := strings.Split(trimmed, "/")
		seg = parts[len(parts)-1]
	}
	seg = strings.TrimLeft(seg, ":*")

	var sb strings.Builder
	for _, r := range seg {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			sb.WriteRune(r)
		}
	}
	name := strings.ReplaceAll(sb.String(), "-", "_")
	if name == "" {
		return "api"
	}
	if name[0] >= '0' && name[0] <= '9' {
		return "api" + name
	}
	return name
}

// frontendPath 返回前端实际请求路径：web 入口去掉后端 /admin 路由前缀
func frontendPath(entry, apiPath string) string {
	if entry != "web" {
		return apiPath
	}
	if apiPath == "/admin" {
		return "/"
	}
	if strings.HasPrefix(apiPath, "/admin/") {
		return strings.TrimPrefix(apiPath, "/admin")
	}
	return apiPath
}

// sectionSingleParam 从接口文档片段中解析唯一入参字段名；
// 解析不到或字段不止一个时返回空字符串（调用方退化为 data 整体传参）
func sectionSingleParam(section string) string {
	var fields []string
	inTable := false
	for _, line := range strings.Split(section, "\n") {
		line = strings.TrimSpace(line)
		if line == "入参：" || strings.HasPrefix(line, "入参类型 -") {
			inTable = true
			continue
		}
		if !inTable {
			continue
		}
		if strings.HasPrefix(line, "|") {
			field := strings.TrimSpace(strings.Split(strings.Trim(line, "|"), "|")[0])
			if field != "" && field != "字段名称" && !strings.HasPrefix(field, "---") {
				fields = append(fields, field)
			}
			continue
		}
		if line != "" {
			break
		}
	}
	if len(fields) == 1 && jsIdentRegex.MatchString(fields[0]) {
		return fields[0]
	}
	return ""
}
