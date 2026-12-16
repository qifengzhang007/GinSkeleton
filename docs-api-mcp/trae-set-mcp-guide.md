## 在 trae 编辑器，手动配置本项目后端接口 mcp 指南

- 首先在当前目录（docs-api-mcp）手动编译 mcp 可执行文件。
```bash

go build -o docs-api-mcp.exe  -ldflags "-w -s"  -trimpath  ./main.go

```


###  1、首先，打开 TRAE —— 设置 ——MCP —— 添加(手动添加) —— 将如下json字符串复制进去即可。  
###  2、复制 json 内容前，由于每个人的项目路径不同，需要修改以下路径：  

```edit

--command // 表示mcp可执行文件路径
E:/project2025/GinSkeleton/docs-api-mcp/docs-api-mcp.exe  // 该路径是我电脑的mcp可执行文件路径

@args1
--docs-dir // 表示后端文档目录路径
E:/project2025/GinSkeleton/docs-api  // 该路径是我电脑的项目文档目录路径

@args2
--go // 表示go语言可执行文件路径
D:/Go/bin/go.exe  // 该路径是我电脑的go语言可执行文件路径

```

###  3、按照以上要求将路径替换以后，复制json字符串到TRAE中即可。

```json

{
  "mcpServers": {
    "gs2-admin-mcp-api": {
       "command": "E:/project2025/GinSkeleton/docs-api-mcp/docs-api-mcp.exe",
      "args": [
        "--docs-dir",  "E:/project2025/GinSkeleton/docs-api",
        "--go", "D:/Go/bin/go.exe"
      ]
    }
  }
}

```


###  4、多个项目同时开发，mcp配置示例： 
```json
{
  "mcpServers": {
    "gs2-admin-mcp-api": {
      "command": "D:/tools/docs-api-mcp/docs-api-mcp.exe",
      "args": ["--docs-dir", "F:/OpenSource/gin-skeleton-admin2-backend/docs-api", "--go", "D:/Go/bin/go.exe"]
    },
    "crm-admin-mcp-api": {
      "command": "D:/tools/docs-api-mcp/docs-api-mcp.exe",
      "args": ["--docs-dir", "F:/OpenSource/crm-backend/docs-api", "--go", "D:/Go/bin/go.exe"]
    },
    "erp-admin-mcp-api": {
      "command": "D:/tools/docs-api-mcp/docs-api-mcp.exe",
      "args": ["--docs-dir", "F:/OpenSource/erp-backend/docs-api", "--go", "D:/Go/bin/go.exe"]
    }
  }
}
```

###  5、如果 mcp 配置后，相关的路径参数出现了变化，请通过 trae 配置界面卸载、重新添加即可。



### 在 trae 中使用 mcp 接口提供的功能
```
直接使用自然语言与trae交互，由 trae 自动调用 mcp 接口。

1、生成整个项目后端接口文档，你可以说：
 请通过 mcp -> gs2-admin-mcp-api 生成整个项目后端接口文档,项目入口：web 。

2、生成/更新项目后端特定路由组的接口文档，以请假业务接口文档为例，你可以说：
 请通过 mcp -> gs2-admin-mcp-api 生成项目后端请假业务接口文档,项目入口：web,路由组：leave_request 。

3、查询项目所有的路由组，你可以说：
 请通过 mcp -> gs2-admin-mcp-api 查询项目所有的路由组,项目入口：web 。

4、生成路由组相关的前端接口定义模板文件,你可以说：
 请通过 mcp -> gs2-admin-mcp-api 生成前端 axios 接口代码,项目入口：web,路由组：leave_request 。

5、查询特定接口的入参和出参数据结构,你可以说：
 请通过 mcp -> gs2-admin-mcp-api 查询接口的入参、出参,项目入口：web,接口地址：/leave_request/list 。

```
