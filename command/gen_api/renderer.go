package gen_api

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ginskeleton/app/global/variable"
)

// ---------- manifest 数据结构 ----------

type ManifestApi struct {
	Title  string `json:"title"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Anchor string `json:"anchor"`
}

type ManifestGroup struct {
	Name         string        `json:"name"`
	Comment      string        `json:"comment"`
	File         string        `json:"file"`
	ApiCount     int           `json:"api_count"`
	GeneratedAt  string        `json:"generated_at"`
	Sampled      int           `json:"sampled"`
	NotSampled   int           `json:"not_sampled"`
	PendingCount int           `json:"pending_count"`
	Apis         []ManifestApi `json:"apis"`
}

type Manifest struct {
	ProjectKey  string          `json:"project_key"`
	Description string          `json:"description"`
	McpName     string          `json:"mcp_name"`
	GeneratedAt string          `json:"generated_at"`
	Groups      []ManifestGroup `json:"groups"`
	Pending     []PendingField  `json:"pending_fields"`
}

func docsApiDir() string {
	return filepath.Join(variable.BasePath, "docs-api")
}

// docsEntryDir 指定入口的文档目录（docs-api/<entry>/）
func docsEntryDir(entry string) string {
	return filepath.Join(docsApiDir(), entry)
}

func loadManifest(entry string) *Manifest {
	m := &Manifest{}
	data, err := os.ReadFile(filepath.Join(docsEntryDir(entry), "manifest.json"))
	if err != nil {
		return m
	}
	_ = json.Unmarshal(data, m)
	return m
}

func anchorOf(method, path string) string {
	s := strings.ToLower(method + "-" + strings.Trim(path, "/"))
	s = strings.ReplaceAll(s, "/", "-")
	s = strings.ReplaceAll(s, ":", "-")
	return s
}

// ---------- 生成器 ----------

type Generator struct {
	cfg          *DocsApiConfig
	entry        string // 入口类型：web / api / grpc
	routes       []RouteInfo
	groupOrder   []string
	manifest     *Manifest
	token        string
	tokenErr     error
	fieldNotes   map[string]map[string]string
	groupPending map[string][]PendingField
	oldPending   []PendingField
	targetSet    map[string]bool
}

func NewGenerator(cfg *DocsApiConfig, entry string, routes []RouteInfo, groupOrder []string) *Generator {
	return &Generator{
		cfg:          cfg,
		entry:        entry,
		routes:       routes,
		groupOrder:   groupOrder,
		manifest:     loadManifest(entry),
		fieldNotes:   LoadFieldNotes(entry),
		groupPending: map[string][]PendingField{},
	}
}

// GenerateIndex 仅根据现有 manifest 与路由组文档重新生成 index.html（用于编辑 project-intro.md 后快速刷新内嵌快照，不重新采样接口）
func (g *Generator) GenerateIndex() error {
	if err := os.MkdirAll(docsEntryDir(g.entry), 0777); err != nil {
		return err
	}
	g.ensureProjectIntro()
	if err := g.writeIndexHtml(); err != nil {
		return err
	}
	fmt.Println("[gen-api] 已刷新 index.html：docs-api/" + g.entry + "/index.html（已载入最新 project-intro.md）")
	return nil
}

// Generate 生成目标路由组文档并合并更新 README、manifest、trae-mcp.json
func (g *Generator) Generate(targets []string) error {
	if err := os.MkdirAll(docsEntryDir(g.entry), 0777); err != nil {
		return err
	}

	// 是否需要采样 token
	needToken := false
	for _, r := range g.routes {
		if contains(targets, r.GroupName) && r.Method == "GET" && g.cfg.SampleIsOpen == 1 {
			needToken = true
			break
		}
	}
	if needToken {
		g.token, g.tokenErr = EnsureSampleToken(g.cfg)
		if g.tokenErr != nil {
			fmt.Println("[gen-api] 警告：采样 token 获取失败：", g.tokenErr.Error())
		}
	}

	// 全量生成时清理已登记但当前路由中已不存在的旧分组文档
	if len(targets) == len(g.groupOrder) {
		g.cleanupStaleGroups()
	}

	// 逐组生成
	oldPending := g.manifest.Pending
	targetSet := map[string]bool{}
	for _, t := range targets {
		targetSet[t] = true
	}
	g.oldPending = oldPending
	g.targetSet = targetSet
	for _, groupName := range targets {
		if err := g.generateGroup(groupName); err != nil {
			return err
		}
	}

	// 更新 manifest 元信息与待补充清单
	g.manifest.ProjectKey = g.cfg.ProjectKey
	g.manifest.Description = g.cfg.ProjectDesc
	g.manifest.McpName = g.cfg.McpName + "-mcp-api"
	g.manifest.GeneratedAt = time.Now().Format("2006-01-02 15:04:05")
	g.rebuildPending()

	if err := g.writeManifest(); err != nil {
		return err
	}
	g.ensureProjectIntro()
	if err := g.writeReadme(); err != nil {
		return err
	}
	if err := g.writeIndexHtml(); err != nil {
		return err
	}
	return g.writeTraeMcpJson()
}

func (g *Generator) cleanupStaleGroups() {
	var keep []ManifestGroup
	for _, grp := range g.manifest.Groups {
		if contains(g.groupOrder, grp.Name) {
			keep = append(keep, grp)
		} else {
			_ = os.Remove(filepath.Join(docsEntryDir(g.entry), grp.Name+".md"))
			fmt.Println("[gen-api] 已清理过期路由组文档：", grp.Name+".md")
		}
	}
	g.manifest.Groups = keep
}

// generateGroup 生成单个路由组文档，并更新 manifest 中该组条目
func (g *Generator) generateGroup(groupName string) error {
	var groupRoutes []RouteInfo
	comment := ""
	for _, r := range g.routes {
		if r.GroupName == groupName {
			groupRoutes = append(groupRoutes, r)
			if comment == "" && r.GroupComment != "" {
				comment = r.GroupComment
			}
		}
	}
	if len(groupRoutes) == 0 {
		return fmt.Errorf("路由组 %s 无路由", groupName)
	}

	var apis []ManifestApi
	var pending []PendingField
	sampled, notSampled := 0, 0

	var sb strings.Builder
	sb.WriteString("# " + groupName + " " + truncateRunes(comment, 50) + "\n\n")

	for _, r := range groupRoutes {
		params := ExtractParams(r)

		var sample *SampleResult
		fixed, hasFixed := g.cfg.OutputExamples[strings.ToLower(r.Path)]
		if hasFixed {
			sample = &SampleResult{Source: "出参格式示例", Raw: fixed.Json}
		} else if r.Method == "GET" {
			if g.cfg.SampleIsOpen != 1 {
				sample = &SampleResult{Source: "未采样（采样开关 Sample.IsOpen 未开启）", Raw: ""}
			} else if g.tokenErr != nil {
				sample = &SampleResult{Source: "未采样（" + g.tokenErr.Error() + "）", Raw: ""}
			} else {
				sample = SampleRoute(g.cfg, g.entry, r, params, g.token)
			}
		} else {
			sample = &SampleResult{Source: "统一模板（写操作接口，未真实执行）", Raw: `{"code":200,"data":"","msg":"Success"}`}
		}
		if strings.HasPrefix(sample.Source, "真实采样") {
			sampled++
		} else {
			notSampled++
		}

		anchor := anchorOf(r.Method, r.Path)
		title := simpleTitle(r)
		apis = append(apis, ManifestApi{Title: title, Method: r.Method, Path: r.Path, Anchor: anchor})
		pending = append(pending, g.pendingOf(r.Path, sample)...)

		// 接口条目
		sb.WriteString("<a id=\"" + anchor + "\"></a>\n")
		sb.WriteString("### 接口名称：" + title + "\n")
		sb.WriteString(r.Method + "  " + r.Path + "\n")
		authDesc := "无需 token"
		if r.HasCaptcha {
			authDesc = "无需 token（需要图形验证码校验）"
		}
		if r.NeedToken {
			authDesc = "Header 需要 token 鉴权，参考项目介绍提供的鉴权示例"
		}
		sb.WriteString("鉴权：" + authDesc + "\n")
		if r.AuditLog {
			sb.WriteString("审计日志：开启（自动记录操作人、请求参数等）\n")
		}
		sb.WriteString("\n")

		// 入参
		sb.WriteString("入参类型 - " + formatLabel(params.Format) + " - 示例：\n\n")
		if params.Note == "无参数验证器" {
			sb.WriteString("无参数验证器（直接调用控制器，无表单参数定义）\n\n")
		} else {
			sb.WriteString("| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |\n| --- | --- | --- | --- | --- | --- |\n")
			writeParamTable(&sb, params.Fields, formatLabel(params.Format), "")
			sb.WriteString("\n")
			if example, err := buildExampleJSON(params.Fields); err == nil && example != "" {
				sb.WriteString("入参示例（" + formatLabel(params.Format) + "）：\n\n```json\n" + example + "\n```\n\n")
			}
		}

		// 出参
		sb.WriteString("出参：\n")
		if hasFixed {
			sb.WriteString("\n")
			if fixed.Text != "" {
				sb.WriteString(fixed.Text + "\n\n")
			}
			if fixed.Json != "" {
				rendered := g.renderOutput(r.Path, fixed.Json)
				sb.WriteString("```json\n" + rendered + "\n```\n\n")
			}
			note := fixed.Note
			if note == "" {
				note = "接口返回值动态变化，以上仅为出参格式示例"
			}
			sb.WriteString("出参格式示例：" + note + "\n\n")
		} else if sample.Raw == "" {
			sb.WriteString("\n（未获取出参）\n\n出参来源：" + sample.Source + "\n\n")
		} else {
			rendered := g.renderOutput(r.Path, sample.Raw)
			sb.WriteString("\n```json\n" + rendered + "\n```\n\n出参来源：" + sample.Source + "\n\n")
		}
	}

	// 写入路由组文件
	fileName := groupName + ".md"
	if err := os.WriteFile(filepath.Join(docsEntryDir(g.entry), fileName), []byte(sb.String()), 0666); err != nil {
		return err
	}

	// 更新 manifest 条目（存在则替换，不存在则追加）
	entry := ManifestGroup{
		Name:         groupName,
		Comment:      truncateRunes(comment, 50),
		File:         fileName,
		ApiCount:     len(groupRoutes),
		GeneratedAt:  time.Now().Format("2006-01-02 15:04:05"),
		Sampled:      sampled,
		NotSampled:   notSampled,
		PendingCount: len(pending),
		Apis:         apis,
	}
	replaced := false
	for i := range g.manifest.Groups {
		if g.manifest.Groups[i].Name == groupName {
			g.manifest.Groups[i] = entry
			replaced = true
			break
		}
	}
	if !replaced {
		g.manifest.Groups = append(g.manifest.Groups, entry)
	}
	g.groupPending[groupName] = pending

	fmt.Printf("[gen-api] 路由组 %s 生成完成：接口 %d 个，真实采样 %d，未采样 %d，待补充字段 %d\n",
		groupName, entry.ApiCount, sampled, notSampled, entry.PendingCount)
	return nil
}

// truncateRunes 按字符截断（中文按 1 个字计算），超长以 … 结尾
func truncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}

// simpleTitle 简洁接口名称：优先注释；无注释取路径最后一段（如 login、list），超 50 字截断
func simpleTitle(r RouteInfo) string {
	title := strings.TrimSpace(r.Comment)
	if title == "" {
		trimmed := strings.Trim(r.Path, "/")
		if trimmed == "" {
			title = r.Method
		} else {
			parts := strings.Split(trimmed, "/")
			title = parts[len(parts)-1]
		}
	}
	return truncateRunes(title, 50)
}

// formatLabel 入参类型展示值：query / form-data / json
func formatLabel(format string) string {
	switch format {
	case "json":
		return "json"
	case "query":
		return "query"
	default:
		return "form-data"
	}
}

// writeParamTable 递归写出入参表（嵌套结构以 children[].xxx 呈现）
func writeParamTable(sb *strings.Builder, fields []ParamField, inputType, prefix string) {
	for _, f := range fields {
		name := prefix + f.Name
		required := "否"
		if f.Required {
			required = "是"
		}
		typeStr := f.GoType
		if f.IsArray {
			if len(f.Children) > 0 {
				typeStr = "object[]"
			} else {
				typeStr = f.GoType + "[]"
			}
		}
		example := exampleToString(f.Example)
		if f.Children != nil {
			if f.IsArray {
				example = "[{...}]"
			} else {
				example = "{...}"
			}
		}
		sb.WriteString("| " + name + " | " + typeStr + " | " + inputType + " | " + required + " | " + example + " | " + f.Comment + " |\n")
		if len(f.Children) > 0 {
			childPrefix := prefix + f.Name
			if f.IsArray {
				childPrefix += "[]."
			} else {
				childPrefix += "."
			}
			writeParamTable(sb, f.Children, inputType, childPrefix)
		}
	}
}

// buildExampleJSON 构造入参示例 json
func buildExampleJSON(fields []ParamField) (string, error) {
	obj := fieldsToExampleMap(fields)
	if len(obj) == 0 {
		return "", nil
	}
	out, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func fieldsToExampleMap(fields []ParamField) map[string]interface{} {
	obj := map[string]interface{}{}
	for _, f := range fields {
		if f.Children != nil {
			if f.IsArray {
				child := fieldsToExampleMap(f.Children)
				if child == nil {
					child = map[string]interface{}{}
				}
				obj[f.Name] = []interface{}{child}
			} else {
				obj[f.Name] = fieldsToExampleMap(f.Children)
			}
			continue
		}
		obj[f.Name] = f.Example
	}
	return obj
}

// pendingOf 从采样出参中收集待补充字段
func (g *Generator) pendingOf(apiPath string, sample *SampleResult) []PendingField {
	if sample.Raw == "" {
		return nil
	}
	var pending []PendingField
	walkPending(g.fieldNotes, apiPath, sample.Raw, "", &pending)
	return pending
}

// groupFromApiPath 由接口路径推导路由组名（/admin/<group>/<action> → <group>）
func groupFromApiPath(apiPath string) string {
	trimmed := strings.Trim(apiPath, "/")
	if trimmed == "" {
		return "root"
	}
	parts := strings.Split(trimmed, "/")
	if parts[0] == "admin" && len(parts) >= 3 {
		return parts[1]
	}
	return parts[0]
}

// rebuildPending 汇总待补充清单：旧清单中未重新生成的组保留，重新生成的组用最新明细替换
func (g *Generator) rebuildPending() {
	// 本次重新生成的接口路径集合（按路由所属分组判断，兼容 api/grpc 等路径不含组名的入口）
	targetPaths := map[string]bool{}
	for _, r := range g.routes {
		if g.targetSet[r.GroupName] {
			targetPaths[r.Path] = true
		}
	}
	var all []PendingField
	for _, p := range g.oldPending {
		if !targetPaths[p.Path] {
			all = append(all, p)
		}
	}
	for _, grp := range g.manifest.Groups {
		if p, ok := g.groupPending[grp.Name]; ok {
			all = append(all, p...)
		}
	}
	// 按接口路径 + 字段去重
	seen := map[string]bool{}
	var dedup []PendingField
	for _, p := range all {
		key := p.Path + "|" + p.Field
		if !seen[key] {
			seen[key] = true
			dedup = append(dedup, p)
		}
	}
	g.manifest.Pending = dedup
}

func (g *Generator) writeManifest() error {
	// 按路由组采集顺序排序，保证 README / index.html 展示顺序稳定并便于编号
	g.sortManifestGroups()
	out, err := json.MarshalIndent(g.manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(docsEntryDir(g.entry), "manifest.json"), out, 0666)
}

// sortManifestGroups 按采集顺序（g.groupOrder）重排组清单
func (g *Generator) sortManifestGroups() {
	orderIdx := map[string]int{}
	for i, name := range g.groupOrder {
		orderIdx[name] = i
	}
	groups := g.manifest.Groups
	// 稳定排序：采集顺序优先，不在采集清单中的组（历史遗留）保持相对顺序排在后面
	sortSliceStableMap(groups, func(a, b ManifestGroup) bool {
		ia, oka := orderIdx[a.Name]
		ib, okb := orderIdx[b.Name]
		if oka && okb {
			return ia < ib
		}
		if oka {
			return true
		}
		return false
	})
}

func sortSliceStableMap(arr []ManifestGroup, less func(a, b ManifestGroup) bool) {
	for i := 1; i < len(arr); i++ {
		for j := i; j > 0 && less(arr[j], arr[j-1]); j-- {
			arr[j], arr[j-1] = arr[j-1], arr[j]
		}
	}
}

// writeReadme 生成 README.md（第一章授权说明 + 各路由组章节（按采集顺序自动编号） + 待补充清单）
func (g *Generator) writeReadme() error {
	var sb strings.Builder
	sb.WriteString("# " + g.manifest.ProjectKey + " 接口文档（" + g.entry + " 入口）\n\n")
	sb.WriteString("> 推荐使用浏览器打开同目录下的 [index.html](index.html) 阅读（左侧树形导航，阅读体验更好）。\n\n")
	if g.manifest.Description != "" {
		sb.WriteString("项目简介：" + g.manifest.Description + "\n\n")
	}
	sb.WriteString("MCP 名称：" + g.manifest.McpName + "  \n")
	sb.WriteString("数据生成时间：" + g.manifest.GeneratedAt + "\n\n")

	// 第一章：接口授权说明（web/api 入口有登录鉴权，grpc 入口跳过）
	// 0.项目介绍（手动维护，自动生成模板；已存在则原样引用）
	if intro := g.loadProjectIntro(); intro != "" {
		sb.WriteString("## 0、项目介绍\n\n")
		sb.WriteString("> 本章内容来自 docs-api/" + g.entry + "/project-intro.md（手动维护，重新生成时不会被覆盖）\n\n")
		sb.WriteString(intro + "\n\n")
	}
	if g.entry != "grpc" {
		tokenExpire := variable.ConfigYml.GetInt64("Token.JwtTokenCreatedExpireAt")
		refreshAllow := variable.ConfigYml.GetInt64("Token.JwtTokenRefreshAllowSec")
		captchaIdKey := variable.ConfigYml.GetString("Captcha.captchaId")
		captchaValueKey := variable.ConfigYml.GetString("Captcha.captchaValue")
		loginPath, refreshPath := "/admin/users/login", "/admin/users/refreshtoken"
		for _, r := range g.routes {
			if strings.HasSuffix(r.Path, "/users/login") {
				loginPath = r.Path
			}
			if strings.HasSuffix(r.Path, "/users/refreshtoken") {
				refreshPath = r.Path
			}
		}
		sb.WriteString("## 一、接口授权说明\n\n")
		sb.WriteString("### 1.1 获取验证码\n\nGET /captcha/  返回验证码 id 与图片地址，登录前必须先获取。\n\n")
		sb.WriteString("### 1.2 登录获取 token\n\nPOST " + loginPath + "  表单：" + captchaIdKey + "、" + captchaValueKey + "、user_name、pass\n\n")
		sb.WriteString("### 1.3 请求携带 token\n\nHeader  Authorization: Bearer <token>，有效期 " + strconvI64(tokenExpire) + " 秒\n\n")
		sb.WriteString("### 1.4 刷新 token\n\nPOST " + refreshPath + "，过期后 " + strconvI64(refreshAllow) + " 秒内可用旧 token 换新 token\n\n")
		sb.WriteString("### 1.5 接口权限\n\n按用户所属组织机构节点 + 接口路径 + 请求方式校验（casbin），无权限返回 HTTP 405。\n\n")
		sb.WriteString("### 1.6 统一响应格式与错误码\n\n`{\"code\":200,\"msg\":\"Success\",\"data\":{}}`；200 成功、401 token 失效、405 无接口权限、400 参数校验失败。\n\n")
	}

	// 路由组章节（按采集顺序自动编号）
	for i, grp := range g.manifest.Groups {
		sb.WriteString("## " + strconv.Itoa(i+1) + "、" + grp.Name + " " + grp.Comment + "\n\n")
		sb.WriteString("| 接口 | 方法 | 路径 | 说明 | 详情 |\n| --- | --- | --- | --- | --- |\n")
		for _, api := range grp.Apis {
			link := grp.File + "#" + api.Anchor
			sb.WriteString("| " + api.Title + " | " + api.Method + " | " + api.Path + " |  | [查看](" + link + ") |\n")
		}
		sb.WriteString("\n")
	}

	// 待补充清单
	sb.WriteString("## 出参含义待补充清单\n\n")
	if len(g.manifest.Pending) == 0 {
		sb.WriteString("无，全部出参字段含义已补充。\n")
	} else {
		sb.WriteString("| 接口 | 字段 |\n| --- | --- |\n")
		for _, p := range g.manifest.Pending {
			sb.WriteString("| " + p.Path + " | " + p.Field + " |\n")
		}
	}
	return os.WriteFile(filepath.Join(docsEntryDir(g.entry), "README.md"), []byte(sb.String()), 0666)
}

// writeTraeMcpJson 生成 Trae 对接参数并打印
func (g *Generator) writeTraeMcpJson() error {
	rootAbs := variable.BasePath
	goPath, err := exec.LookPath("go")
	if err != nil {
		goPath = "go"
	}
	mcpExe := filepath.Join(rootAbs, "docs-api-mcp", "docs-api-mcp.exe")
	payload := map[string]interface{}{
		"mcpServers": map[string]interface{}{
			g.manifest.McpName: map[string]interface{}{
				"command": mcpExe,
				"args":    []string{"--docs-dir", filepath.Join(rootAbs, "docs-api"), "--go", goPath},
			},
		},
	}
	out, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(docsApiDir(), "trae-mcp.json"), out, 0666); err != nil {
		return err
	}
	fmt.Println("[gen-api] Trae MCP 对接参数（docs-api/trae-mcp.json）：")
	fmt.Println(string(out))
	if _, err := os.Stat(mcpExe); os.IsNotExist(err) {
		fmt.Println("[gen-api] 提示：MCP 可执行文件尚未编译，请在 docs-api-mcp/ 目录内执行：go build -o docs-api-mcp.exe .")
	}
	return nil
}

// ---------- 出参渲染（带 // 注释） ----------

type jsonNode struct {
	isObj bool
	isArr bool
	keys  []string
	vals  map[string]*jsonNode
	arr   []*jsonNode
	raw   string // 标量原文
	isStr bool
}

func decodeJSON(text string) *jsonNode {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v interface{}
	if err := dec.Decode(&v); err != nil {
		return nil
	}
	return buildNode(v)
}

func buildNode(v interface{}) *jsonNode {
	n := &jsonNode{}
	switch t := v.(type) {
	case map[string]interface{}:
		n.isObj = true
		n.vals = map[string]*jsonNode{}
		for _, k := range orderedKeys(t) {
			n.keys = append(n.keys, k)
			n.vals[k] = buildNode(t[k])
		}
	case []interface{}:
		n.isArr = true
		for _, item := range t {
			n.arr = append(n.arr, buildNode(item))
		}
	case string:
		n.raw = t
		n.isStr = true
	default:
		if t == nil {
			n.raw = "null"
		} else {
			n.raw = fmt.Sprintf("%v", t)
		}
	}
	return n
}

func orderedKeys(m map[string]interface{}) []string {
	// 保持 json 对象原有的插入顺序（parse 时 map 无序，这里退化为按原始文本顺序不可行，
	// 采用稳定排序保证输出确定性）
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// 常见字段优先排序，保证 code/msg/data 顺序稳定
	priority := map[string]int{"code": 0, "msg": 1, "data": 2, "count": 3}
	sortSliceStable(keys, func(a, b string) bool {
		pa, oka := priority[a]
		pb, okb := priority[b]
		if oka && okb {
			return pa < pb
		}
		if oka {
			return true
		}
		if okb {
			return false
		}
		return a < b
	})
	return keys
}

func sortSliceStable(arr []string, less func(a, b string) bool) {
	for i := 1; i < len(arr); i++ {
		for j := i; j > 0 && less(arr[j], arr[j-1]); j-- {
			arr[j], arr[j-1] = arr[j-1], arr[j]
		}
	}
}

// renderOutput 渲染带 // 注释的出参 json，并收集待补充字段
func (g *Generator) renderOutput(apiPath, raw string) string {
	node := decodeJSON(raw)
	if node == nil {
		return raw
	}
	var lines []string
	g.renderNode(node, "", "", 0, &lines, apiPath)
	return strings.Join(lines, "\n")
}

func (g *Generator) renderNode(n *jsonNode, key, parentPath string, indent int, lines *[]string, apiPath string) {
	pad := strings.Repeat("  ", indent)
	path := parentPath
	if key != "" {
		if path == "" {
			path = key
		} else {
			path = parentPath + "." + key
		}
	}

	switch {
	case n.isObj:
		if key != "" {
			*lines = append(*lines, pad+quoteJSONKey(key)+": {")
		} else {
			*lines = append(*lines, pad+"{")
		}
		for _, k := range n.keys {
			if k == "__list_truncated__" {
				*lines = append(*lines, pad+"  // "+n.vals[k].raw)
				continue
			}
			g.renderNode(n.vals[k], k, path, indent+1, lines, apiPath)
		}
		if key != "" {
			meaning := meaningFor(g.fieldNotes, apiPath, parentPath, key)
			if meaning == "" {
				meaning = "（待补充）"
			}
			*lines = append(*lines, pad+"}"+commentSuffix(key, meaning))
		} else {
			*lines = append(*lines, pad+"}")
		}
	case n.isArr:
		if key != "" {
			*lines = append(*lines, pad+quoteJSONKey(key)+": [")
		} else {
			*lines = append(*lines, pad+"[")
		}
		for _, item := range n.arr {
			g.renderNode(item, "", path, indent+1, lines, apiPath)
		}
		if key != "" {
			meaning := meaningFor(g.fieldNotes, apiPath, parentPath, key)
			if meaning == "" {
				meaning = "（待补充）"
			}
			*lines = append(*lines, pad+"]"+commentSuffix(key, meaning))
		} else {
			*lines = append(*lines, pad+"]")
		}
	default:
		val := n.raw
		if n.isStr {
			val = strconv.Quote(n.raw)
		}
		meaning := meaningFor(g.fieldNotes, apiPath, parentPath, key)
		if meaning == "" {
			meaning = "（待补充）"
		}
		if key != "" {
			*lines = append(*lines, pad+quoteJSONKey(key)+": "+val+","+commentSuffix(key, meaning))
		} else {
			*lines = append(*lines, pad+val+",")
		}
	}
}

func commentSuffix(key, meaning string) string {
	return "  // " + meaning
}

func quoteJSONKey(key string) string {
	return strconv.Quote(key)
}

func strconvI64(v int64) string {
	return fmt.Sprintf("%d", v)
}
