package gen_api

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"reflect"
	"strconv"
	"strings"

	"ginskeleton/app/core/container"
	"ginskeleton/app/global/consts"
	"ginskeleton/app/global/variable"
)

// ParamField 入参字段
type ParamField struct {
	Name     string
	GoType   string
	Required bool
	Example  interface{}   // 最小合法示例值
	Comment  string        // 字段行尾中文注释
	Children []ParamField  // 嵌套结构体字段
	IsArray  bool          // 是否为数组/切片
}

// ApiParams 某接口的入参定义
type ApiParams struct {
	Format string       // json / query / form
	Fields []ParamField
	Note   string       // 无参数验证器等说明
}

var (
	pkgStructComments = map[string]map[string]map[string]string{} // pkgPath -> structName -> field -> comment
	pkgBindFormat     = map[string]map[string]string{}            // pkgPath -> recvTypeName -> format
	moduleName        string
)

func getModuleName() string {
	if moduleName != "" {
		return moduleName
	}
	lines := readFileLines(variable.BasePath + "/go.mod")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "module ") {
			moduleName = strings.TrimSpace(strings.TrimPrefix(l, "module "))
			break
		}
	}
	if moduleName == "" {
		moduleName = "ginskeleton"
	}
	return moduleName
}

// pkgDir 将 go 包导入路径转为磁盘目录
func pkgDir(pkgPath string) string {
	return variable.BasePath + strings.TrimPrefix(pkgPath, getModuleName())
}

// loadPkgAst 解析包目录，缓存结构体字段注释与 CheckParams 绑定格式
func loadPkgAst(pkgPath string) {
	if _, ok := pkgStructComments[pkgPath]; ok {
		return
	}
	comments := map[string]map[string]string{}
	binds := map[string]string{}
	pkgStructComments[pkgPath] = comments
	pkgBindFormat[pkgPath] = binds

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, pkgDir(pkgPath), nil, parser.ParseComments)
	if err != nil {
		return
	}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				// CheckParams 方法：判定提交格式
				if fd.Name.Name == "CheckParams" && fd.Recv != nil && len(fd.Recv.List) > 0 {
					recvName := recvTypeName(fd.Recv.List[0].Type)
					if recvName != "" {
						format := "form"
						ast.Inspect(fd.Body, func(n ast.Node) bool {
							if sel, ok := n.(*ast.SelectorExpr); ok {
								switch sel.Sel.Name {
								case "ShouldBindJSON":
									format = "json"
								case "ShouldBind":
									if format != "json" {
										format = "form"
									}
								}
							}
							return true
						})
						binds[recvName] = format
					}
				}
				// 结构体字段行尾注释
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					fieldComments := map[string]string{}
					for _, field := range st.Fields.List {
						if len(field.Names) == 0 || field.Comment == nil {
							continue
						}
						text := strings.TrimSpace(strings.TrimPrefix(field.Comment.List[0].Text, "//"))
						if text != "" {
							fieldComments[field.Names[0].Name] = text
						}
					}
					comments[ts.Name.Name] = fieldComments
				}
			}
		}
	}
}

func recvTypeName(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.StarExpr:
		return recvTypeName(v.X)
	case *ast.IndexExpr:
		return recvTypeName(v.X)
	}
	return ""
}

// ExtractParams 提取某路由的入参定义（通过验证器容器 + 反射）
func ExtractParams(route RouteInfo) *ApiParams {
	if route.ValidatorKey == "" {
		format := "query"
		if route.Method != "GET" {
			format = "form"
		}
		return &ApiParams{Format: format, Note: "无参数验证器"}
	}

	containers := container.CreateContainersFactory()
	instance := containers.Get(consts.ValidatorPrefix + route.ValidatorKey)
	if instance == nil {
		format := "query"
		if route.Method != "GET" {
			format = "form"
		}
		return &ApiParams{Format: format, Note: "无参数验证器"}
	}

	t := reflect.TypeOf(instance)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// 提交格式：解析验证器结构体所在包的 CheckParams
	format := "form"
	if route.Method == "GET" {
		format = "query"
	}
	loadPkgAst(t.PkgPath())
	if f, ok := pkgBindFormat[t.PkgPath()][t.Name()]; ok {
		if route.Method == "GET" {
			format = "query" // GET 一律按 query 呈现
		} else if f == "json" {
			format = "json"
		} else {
			format = "form"
		}
	} else {
		// 外层结构体未直接定义 CheckParams 时，检查其内嵌类型所在包
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.Anonymous && f.Type.Kind() == reflect.Struct {
				emb := f.Type
				for emb.Kind() == reflect.Ptr {
					emb = emb.Elem()
				}
				loadPkgAst(emb.PkgPath())
				if bf, ok := pkgBindFormat[emb.PkgPath()][emb.Name()]; ok && bf == "json" {
					format = "json"
					break
				}
			}
		}
	}

	p := &ApiParams{Format: format}
	p.Fields = walkFields(t, map[reflect.Type]bool{})
	return p
}

// walkFields 反射递归读取字段（嵌入结构体展开平铺，业务结构体字段嵌套展开）
func walkFields(t reflect.Type, seen map[reflect.Type]bool) []ParamField {
	if seen[t] {
		return nil
	}
	seen[t] = true
	defer delete(seen, t)

	var fields []ParamField
	loadPkgAst(t.PkgPath())
	structComments := pkgStructComments[t.PkgPath()][t.Name()]

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		ft := f.Type
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		// 匿名嵌入结构体：字段平铺到当前层级
		if f.Anonymous && ft.Kind() == reflect.Struct {
			fields = append(fields, walkFields(ft, seen)...)
			continue
		}
		// 无 form/json 标签的普通字段（如时间等）跳过
		jsonTag := f.Tag.Get("json")
		formTag := f.Tag.Get("form")
		if jsonTag == "" && formTag == "" {
			continue
		}
		name := strings.Split(formTag, ",")[0]
		if name == "" || name == "-" {
			name = strings.Split(jsonTag, ",")[0]
		}
		if name == "" || name == "-" {
			continue
		}

		pf := ParamField{
			Name:     name,
			GoType:   ft.Kind().String(),
			Required: strings.Contains(f.Tag.Get("binding"), "required"),
			Comment:  structComments[f.Name],
		}
		pf.Example = exampleOf(ft, f.Tag.Get("binding"))

		// 结构体切片/结构体字段：递归展开子字段
		elemType := ft
		if ft.Kind() == reflect.Slice || ft.Kind() == reflect.Array {
			pf.IsArray = true
			elemType = ft.Elem()
			for elemType.Kind() == reflect.Ptr {
				elemType = elemType.Elem()
			}
		}
		if elemType.Kind() == reflect.Struct && !isTimeType(elemType) {
			pf.Children = walkFields(elemType, seen)
		}
		fields = append(fields, pf)
	}
	return fields
}

func isTimeType(t reflect.Type) bool {
	return t.PkgPath() == "time" && t.Name() == "Time"
}

// exampleOf 按 binding 规则生成最小合法示例值
func exampleOf(t reflect.Type, binding string) interface{} {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	minVal := parseBindingMin(binding)
	switch t.Kind() {
	case reflect.String:
		if minVal >= 1 || strings.Contains(binding, "required") {
			return "示例内容"
		}
		return ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if minVal >= 1 || strings.Contains(binding, "required") {
			return 1
		}
		return 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return 1
	case reflect.Float32, reflect.Float64:
		if minVal >= 1 || strings.Contains(binding, "required") {
			return 1.0
		}
		return 0
	case reflect.Bool:
		return true
	case reflect.Slice, reflect.Array:
		return []interface{}{exampleOf(t.Elem(), binding)}
	}
	return nil
}

func parseBindingMin(binding string) int {
	for _, part := range strings.Split(binding, ",") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "min=") {
			if n, err := strconv.Atoi(strings.TrimPrefix(part, "min=")); err == nil {
				return n
			}
		}
	}
	return 0
}

func readFileLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Split(string(data), "\n")
}
