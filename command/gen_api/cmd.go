package gen_api

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var Cmd = &cobra.Command{
	Use:   "gen-api",
	Short: "生成后端项目的接口文档（docs-api/<入口>/）",
	Long: `生成后端项目的接口文档，供前端开发与 MCP 查询使用。必须指定入口类型：web、api、grpc。
调用方法：
	1.进入项目根目录。
	2.执行 go run cmd/cli/main.go gen-api -h 查看使用指南
	3.执行 go run cmd/cli/main.go gen-api web users            // 为 web 入口生成该路由组
	4.执行 go run cmd/cli/main.go gen-api web users,upload    // 生成多个路由组（逗号拼接）
	5.执行 go run cmd/cli/main.go gen-api web all             // 为 web 入口生成全部路由组
	6.执行 go run cmd/cli/main.go gen-api api all / gen-api grpc all   // 为 api、grpc 入口生成
	7.执行 go run cmd/cli/main.go gen-api web index           // 仅刷新 index.html（编辑 project-intro.md 后快速更新内嵌快照，不重新采样接口）`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 || strings.TrimSpace(args[0]) == "" {
			fmt.Println("[gen-api] 终止：请指定入口类型与路由组名称。")
			fmt.Println("入口类型（必选）：web（后台管理系统）、api（门户网站）、grpc（grpc 服务）")
			fmt.Println("用法：gen-api <web|api|grpc> <路由组1[,路由组2,...] | all>")
			fmt.Println("示例：gen-api web leave_request,purchase_contract 或 gen-api web all")
			os.Exit(1)
		}
		entry := strings.ToLower(strings.TrimSpace(args[0]))
		if !contains(supportedEntries, entry) {
			fmt.Printf("[gen-api] 终止：入口类型 %q 不存在。可用的入口类型：%s\n", entry, strings.Join(supportedEntries, "、"))
			os.Exit(1)
		}
		if len(args) < 2 || strings.TrimSpace(args[1]) == "" {
			fmt.Println("[gen-api] 终止：请指定要生成的路由组名称。")
			fmt.Println("用法：gen-api " + entry + " <路由组1[,路由组2,...] | all | index>")
			os.Exit(1)
		}
		if err := run(entry, strings.TrimSpace(args[1])); err != nil {
			fmt.Println("[gen-api] 执行失败：", err.Error())
			os.Exit(1)
		}
	},
}

func run(entry, groupsArg string) error {
	cfg := LoadDocsApiConfig()

	// 1.静态提取路由
	routes, groupOrder, err := ScanRoutes(entry)
	if err != nil {
		return fmt.Errorf("路由静态提取失败: %w", err)
	}

	// 2.解析目标路由组（index 为特殊参数：仅刷新 index.html 内嵌内容）
	allGroups := groupOrder
	var targets []string
	groupsArg = strings.TrimSpace(groupsArg)
	if strings.EqualFold(groupsArg, "index") {
		return NewGenerator(cfg, entry, routes, groupOrder).GenerateIndex()
	}
	if groupsArg == "all" || groupsArg == "ALL" || groupsArg == "All" {
		targets = allGroups
	} else {
		for _, g := range strings.Split(groupsArg, ",") {
			g = strings.TrimSpace(g)
			if g == "" {
				continue
			}
			if !contains(allGroups, g) {
				fmt.Printf("[gen-api] 终止：入口 %s 下路由组 %q 不存在。可用的路由组如下：\n", entry, g)
				for _, name := range allGroups {
					fmt.Printf("  - %s\n", name)
				}
				os.Exit(1)
			}
			if !contains(targets, g) {
				targets = append(targets, g)
			}
		}
		if len(targets) == 0 {
			fmt.Println("[gen-api] 终止：未指定有效的路由组名称。")
			fmt.Println("用法：gen-api " + entry + " <路由组1[,路由组2,...] | all | index>")
			os.Exit(1)
		}
	}

	// 3.逐组提取入参、采样、渲染
	gen := NewGenerator(cfg, entry, routes, groupOrder)
	return gen.Generate(targets)
}

func contains(arr []string, s string) bool {
	for _, v := range arr {
		if v == s {
			return true
		}
	}
	return false
}
