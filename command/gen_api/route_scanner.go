package gen_api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
)

// RouteInfo 单条路由的静态提取结果
type RouteInfo struct {
	GroupName    string // 路由组名称（取分组路径最后一段）
	GroupComment string // 分组上方中文注释
	Method       string // GET/POST/...
	Path         string // 完整路径，如 /admin/users/list
	Comment      string // 路由上方中文注释
	ValidatorKey string // 验证器 key（不含前缀），空表示无验证器
	Handler      string // 无验证器时的处理器描述
	NeedToken    bool
	AuditLog     bool
	HasCaptcha   bool
}

type groupVar struct {
	path     string            // 分组自身的路径段
	parent   string            // 父分组变量名（"" 表示根 router）
	handlers []string          // 创建时继承的中间件调用文本
	comment  string            // 分组上方注释
	order    int               // 出现顺序
}

var httpMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true,
	"PATCH": true, "HEAD": true, "OPTIONS": true, "Any": true,
}

// 支持的入口类型
var supportedEntries = []string{"web", "api", "grpc"}

// ScanRoutes 按入口解析 routers/<entry>.go，提取全部路由/服务
func ScanRoutes(entry string) (routes []RouteInfo, groupOrder []string, err error) {
	if entry == "grpc" {
		return scanGrpcRoutes()
	}
	filePath := filepath.Join(variable.BasePath, "routers", entry+".go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}

	// 手动实现注释归属：CommentMap 不会把独立行注释关联到语句节点，
	// 这里按「注释位于上一条语句结束与本条语句开始之间」的规则归属。
	// 返回（第一行, 全部文本）：接口名称只取第一行，避免多行说明拼接导致名称杂乱。
	consumed := map[int]bool{}
	commentFor := func(prevEnd, stmtPos token.Pos) (first string, all string) {
		var texts []string
		prevLine := 0
		if prevEnd != token.NoPos {
			prevLine = fset.Position(prevEnd).Line
		}
		for i, cg := range f.Comments {
			if consumed[i] {
				continue
			}
			// 与上一条语句同行的行尾注释（trailing comment）归属于语句本身，不计入下一条语句
			if prevEnd != token.NoPos && fset.Position(cg.End()).Line <= prevLine {
				continue
			}
			if cg.End() < stmtPos {
				for _, c := range cg.List {
					t := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*"))
					t = strings.TrimSpace(strings.TrimSuffix(t, "*/"))
					if t != "" {
						texts = append(texts, t)
					}
				}
				consumed[i] = true
			}
		}
		all = strings.Join(texts, " ")
		if len(texts) > 0 {
			first = texts[0]
		}
		return first, all
	}

	// 根 router 也视为一个分组变量
	groups := map[string]*groupVar{
		"router": {path: "", parent: "", comment: ""},
	}
	groupOrderByVar := []string{}
	nameToComment := map[string]string{} // 分组名 -> 注释
	groupNameOrder := []string{}
	registerGroupName := func(name, comment string) {
		if _, ok := nameToComment[name]; !ok {
			nameToComment[name] = comment
			groupNameOrder = append(groupNameOrder, name)
		} else if nameToComment[name] == "" && comment != "" {
			nameToComment[name] = comment
		}
	}

	var evaluateString func(e ast.Expr) string
	evaluateString = func(e ast.Expr) string {
		// 支持 字符串字面量 与 const.ValidatorPrefix + "xxx" 拼接
		switch v := e.(type) {
		case *ast.BasicLit:
			if v.Kind == token.STRING {
				return strings.Trim(v.Value, "`\"")
			}
		case *ast.BinaryExpr:
			if v.Op == token.ADD {
				return evaluateString(v.X) + evaluateString(v.Y)
			}
		case *ast.Ident:
			if v.Obj != nil && v.Obj.Kind == ast.Con && v.Obj.Decl != nil {
				if vs, ok := v.Obj.Decl.(*ast.ValueSpec); ok && len(vs.Values) > 0 {
					return evaluateString(vs.Values[0])
				}
			}
		}
		return ""
	}

	// callChain 解析 a.b(...).c(...) 链式调用，返回根接收者变量名与依次的方法调用
	parseChain := func(call *ast.CallExpr) (root string, calls []*ast.SelectorExpr) {
		var collect func(e ast.Expr)
		collect = func(e ast.Expr) {
			switch v := e.(type) {
			case *ast.CallExpr:
				collect(v.Fun)
			case *ast.SelectorExpr:
				collect(v.X)
				calls = append(calls, v)
			case *ast.Ident:
				root = v.Name
			case *ast.UnaryExpr: // (&xxx.Controller{}).Method
				collect(v.X)
			case *ast.CompositeLit:
				// 复合字面量方法调用，根接收者视为空
			case *ast.ParenExpr:
				collect(v.X)
			}
		}
		collect(call)
		return root, calls
	}

	// 中间件分类文本
	joinHandler := func(call *ast.CallExpr) string {
		var sb strings.Builder
		ast.Inspect(call, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := sel.X.(*ast.Ident); ok {
					sb.WriteString(x.Name + "." + sel.Sel.Name + " ")
				}
			}
			return true
		})
		return sb.String()
	}

	// fullGroupPath 计算分组完整路径
	fullGroupPath := func(g *groupVar) string {
		var segs []string
		cur := g
		for cur != nil {
			if cur.path != "" {
				segs = append([]string{cur.path}, segs...)
			}
			if cur.parent == "" {
				break
			}
			cur = groups[cur.parent]
		}
		return normalizePath(strings.Join(segs, "/"))
	}

	// recordRoute 登记一条路由
	recordRoute := func(root string, methodSel *ast.SelectorExpr, call *ast.CallExpr, routeComment string) {
		g, ok := groups[root]
		if !ok {
			return
		}
		method := methodSel.Sel.Name
		args := call.Args
		if len(args) == 0 {
			return
		}
		relPath := evaluateString(args[0])
		if method == "Static" {
			relPath = relPath + "/*filepath"
			method = "GET"
		}
		if httpMethods[methodSel.Sel.Name] == false && methodSel.Sel.Name != "Static" {
			return
		}
		full := joinPath(fullGroupPath(g), relPath)

		needToken, audit, captcha := false, false, false
		// 分组链上继承的中间件
		for _, h := range g.handlers {
			if strings.Contains(h, "CheckTokenAuth") {
				needToken = true
			}
			if strings.Contains(h, "CheckCaptchaAuth") {
				captcha = true
			}
		}
		// 路由参数中的中间件
		var validatorKey, handlerDesc string
		for _, a := range args[1:] {
			ac, ok := a.(*ast.CallExpr)
			if !ok {
				continue
			}
			h := joinHandler(ac)
			if strings.Contains(h, "operate_log.RecordOperate") {
				audit = true
			}
			if strings.Contains(h, "validatorFactory.Create") && len(ac.Args) > 0 {
				validatorKey = evaluateString(ac.Args[0])
				validatorKey = strings.TrimPrefix(validatorKey, consts.ValidatorPrefix)
			}
			if validatorKey == "" && len(ac.Args) == 0 {
				handlerDesc = exprText(ac)
			}
		}
		if handlerDesc == "" && validatorKey == "" {
			// 直接使用控制器或函数字面量
			for _, a := range args[1:] {
				if _, ok := a.(*ast.FuncLit); ok {
					handlerDesc = "匿名处理函数"
					break
				}
			}
			if handlerDesc == "" {
				handlerDesc = exprText(args[len(args)-1])
			}
		}

		name := groupNameOfPath(fullGroupPath(g))
		registerGroupName(name, g.comment)
		routes = append(routes, RouteInfo{
			GroupName:    name,
			GroupComment: nameToComment[name],
			Method:       strings.ToUpper(method),
			Path:         full,
			Comment:      routeComment,
			ValidatorKey: validatorKey,
			Handler:      handlerDesc,
			NeedToken:    needToken,
			AuditLog:     audit,
			HasCaptcha:   captcha,
		})
	}

	// execStmt 处理一条语句（prevEnd 为上一条语句的结束位置，用于注释归属）
	var execStmt func(stmt ast.Stmt, prevEnd token.Pos)
	execStmt = func(stmt ast.Stmt, prevEnd token.Pos) {
		switch s := stmt.(type) {
		case *ast.AssignStmt:
			// x := y.Group("path")
			for i, rhs := range s.Rhs {
				call, ok := rhs.(*ast.CallExpr)
				if !ok {
					continue
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Group" {
					continue
				}
				root, _ := parseChain(call)
				parent, ok := groups[root]
				if !ok || len(call.Args) == 0 {
					continue
				}
				lhs, ok := s.Lhs[i].(*ast.Ident)
				if !ok {
					continue
				}
				comment, _ := commentFor(prevEnd, s.Pos())
				groups[lhs.Name] = &groupVar{
					path:     evaluateString(call.Args[0]),
					parent:   root,
					handlers: append([]string{}, parent.handlers...),
					comment:  comment,
					order:    len(groupOrderByVar),
				}
				groupOrderByVar = append(groupOrderByVar, lhs.Name)
			}
		case *ast.ExprStmt:
			call, ok := s.X.(*ast.CallExpr)
			if !ok {
				return
			}
			root, calls := parseChain(call)
			if root == "" || calls == nil {
				return
			}
			isGroup := false
			if _, ok := groups[root]; ok {
				isGroup = true
			}
			for _, sel := range calls {
				if sel.Sel.Name == "Use" && isGroup {
					g := groups[root]
					if uc, ok := anyCallOf(sel, call); ok {
						for _, a := range uc.Args {
							g.handlers = append(g.handlers, joinHandlerOf(a))
						}
					}
				}
			}
			// 路由注册：链上最后一个方法为 HTTP 方法
			last := calls[len(calls)-1]
			if isGroup && (httpMethods[last.Sel.Name] || last.Sel.Name == "Static") {
				routeComment, _ := commentFor(prevEnd, s.Pos())
				recordRoute(root, last, call, routeComment)
			}
		case *ast.BlockStmt:
			for _, inner := range s.List {
				execStmt(inner, prevEnd)
				prevEnd = inner.End()
			}
		}
	}

	// 遍历全部函数体中的语句（主要是 InitWebRouter）
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
			execStmt(fd.Body, fd.Type.End())
		}
	}

	// 分组注释优先采用「变量名与分组名一致」的分组注释（如 users := backend.Group("users")）
	for varName, gv := range groups {
		gName := groupNameOfPath(fullGroupPath(gv))
		if varName == gName && gv.comment != "" {
			nameToComment[gName] = gv.comment
		}
	}
	for i := range routes {
		if c := nameToComment[routes[i].GroupName]; c != "" {
			routes[i].GroupComment = c
		}
	}

	return routes, groupNameOrder, nil
}

// anyCallOf 在链式调用表达式中找到某个 selector 对应的 CallExpr
func anyCallOf(sel *ast.SelectorExpr, whole *ast.CallExpr) (*ast.CallExpr, bool) {
	var found *ast.CallExpr
	ast.Inspect(whole, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if s, ok := c.Fun.(*ast.SelectorExpr); ok && s == sel {
				found = c
				return false
			}
		}
		return true
	})
	return found, found != nil
}

func joinHandlerOf(e ast.Expr) string {
	var sb strings.Builder
	ast.Inspect(e, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok {
				sb.WriteString(x.Name + "." + sel.Sel.Name + " ")
			}
		}
		return true
	})
	return sb.String()
}

func joinPath(prefix, rel string) string {
	p := strings.TrimSuffix(prefix, "/") + "/" + strings.TrimPrefix(rel, "/")
	return normalizePath(p)
}

// normalizePath 合并重复的斜杠并确保以 / 开头，保留末尾斜杠
func normalizePath(p string) string {
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

func groupNameOfPath(full string) string {
	trimmed := strings.Trim(full, "/")
	if trimmed == "" {
		return "root"
	}
	parts := strings.Split(trimmed, "/")
	return parts[len(parts)-1]
}

func exprText(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.UnaryExpr:
		return exprText(v.X)
	case *ast.CompositeLit:
		if sel, ok := v.Type.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok {
				return x.Name + "." + sel.Sel.Name
			}
		}
	case *ast.CallExpr:
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok {
				return x.Name + "." + sel.Sel.Name
			}
			if x, ok := sel.X.(*ast.ParenExpr); ok {
				return exprText(x)
			}
		}
	case *ast.ParenExpr:
		return exprText(v.X)
	}
	return "直接调用控制器"
}

// scanGrpcRoutes 解析 routers/grpc.go 的 pb 服务注册，并从 service_implement
// 提取每个服务的导出方法作为接口条目（grpc 入口无 HTTP 验证器）。
func scanGrpcRoutes() (routes []RouteInfo, groupOrder []string, err error) {
	filePath := filepath.Join(variable.BasePath, "routers", "grpc.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}

	// 注释归属（同 gin 扫描的规则）
	consumed := map[int]bool{}
	commentFor := func(prevEnd, stmtPos token.Pos) string {
		var texts []string
		for i, cg := range f.Comments {
			if consumed[i] {
				continue
			}
			if cg.End() < stmtPos && (prevEnd == token.NoPos || cg.End() > prevEnd) {
				for _, c := range cg.List {
					t := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*"))
					t = strings.TrimSpace(strings.TrimSuffix(t, "*/"))
					if t != "" {
						texts = append(texts, t)
					}
				}
				consumed[i] = true
			}
		}
		return strings.Join(texts, " ")
	}

	// 1.提取服务注册：xxx_pb.RegisterXxxServer(grpcServ, &service_implement.Yyy{})
	type grpcService struct {
		name    string // 服务名（如 StudentService）
		impl    string // 实现类型名（如 StuService）
		comment string
	}
	var services []grpcService
	prevEnd := token.NoPos
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		for _, stmt := range fd.Body.List {
			es, ok := stmt.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := es.X.(*ast.CallExpr)
			if !ok {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !strings.HasPrefix(sel.Sel.Name, "Register") || !strings.HasSuffix(sel.Sel.Name, "Server") || len(call.Args) < 2 {
				continue
			}
			// 第二个参数：&service_implement.Yyy{}
			impl := ""
			if unary, ok := call.Args[1].(*ast.UnaryExpr); ok {
				if cl, ok2 := unary.X.(*ast.CompositeLit); ok2 {
					if tsel, ok3 := cl.Type.(*ast.SelectorExpr); ok3 {
						impl = tsel.Sel.Name
					}
				}
			}
			if impl == "" {
				continue
			}
			svcName := strings.TrimSuffix(strings.TrimPrefix(sel.Sel.Name, "Register"), "Server")
			services = append(services, grpcService{
				name:    svcName,
				impl:    impl,
				comment: commentFor(prevEnd, es.Pos()),
			})
			prevEnd = es.End()
		}
	}

	// 2.解析 service_implement 包中每个实现类型的导出方法
	implDir := filepath.Join(variable.BasePath, "app", "grpc", "server", "service_implement")
	type methodInfo struct {
		name    string
		comment string
	}
	serviceMethods := map[string][]methodInfo{}
	if entries, err := os.ReadDir(implDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				continue
			}
		 fullPath := filepath.Join(implDir, entry.Name())
			fileData, err := os.ReadFile(fullPath)
			if err != nil {
				continue
			}
			pf, err := parser.ParseFile(fset, fullPath, fileData, parser.ParseComments)
			if err != nil {
				continue
			}
			for _, decl := range pf.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Recv == nil || len(fd.Recv.List) == 0 || !fd.Name.IsExported() {
					continue
				}
				// 接收者类型名
				var recvName string
				switch t := fd.Recv.List[0].Type.(type) {
				case *ast.Ident:
					recvName = t.Name
				case *ast.StarExpr:
					if id, ok := t.X.(*ast.Ident); ok {
						recvName = id.Name
					}
				}
				if recvName == "" {
					continue
				}
				// 排除 pb 生成代码的嵌入方法
				name := fd.Name.Name
				if strings.HasPrefix(name, "Unimplemented") || strings.HasPrefix(name, "mustEmbed") {
					continue
				}
				comment := ""
				if fd.Doc != nil {
					var texts []string
					for _, c := range fd.Doc.List {
						txt := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*"))
						if txt != "" {
							texts = append(texts, txt)
						}
					}
					comment = strings.Join(texts, " ")
				}
				serviceMethods[recvName] = append(serviceMethods[recvName], methodInfo{name: name, comment: comment})
			}
		}
	}

	// 3.组装路由条目
	for _, svc := range services {
		methods := serviceMethods[svc.impl]
		for _, m := range methods {
			routes = append(routes, RouteInfo{
				GroupName:    svc.name,
				GroupComment: svc.comment,
				Method:       "GRPC",
				Path:         "/" + svc.name + "/" + m.name,
				Comment:      m.comment,
				ValidatorKey: "",
				Handler:      svc.impl + "." + m.name,
				NeedToken:    false,
			})
		}
		groupOrder = append(groupOrder, svc.name)
	}
	return routes, groupOrder, nil
}
