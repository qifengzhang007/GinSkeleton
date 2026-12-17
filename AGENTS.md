##   1、项目 
- 1、项目名称：GinSkeleton ，基于gin路由包封装的后端Api接口骨架。
- 2、项目描述：本项目开发技术组合为 go、gin、gorm、mysql、redis、rabbitmq、zap、go-yaml等，有关技术栈语法请通过 mcp context7 自行阅读。
- 3、项目结构介绍,了解项目的意义在于后续开发新功能都可以按照以后模式组织项目架构：

```GinSkeleton
// 项目骨架go代码目录介绍，以下目录结构的开始目录，也就是项目根目录以 go.mod 所在的文件为开始目录。
|-- app
|   |-- aop		// Aop切面demo代码段
|   |   -- users
|   |-- core		// 程序容器部分、用于表单参数器注册、配置文件存储等
|   |   |-- container
|   |   |-- destroy
|   |   -- event_manage
|   |-- global		// 全局变量以及常量、程序运行错误定义
|   |   |-- consts
|   |   |-- my_errors
|   |   |-- variable
|   |-- http		// http相关代码段，主要为控制器、中间件、表单参数验证器
|   |   |-- controller
|   |   |-- middleware // 常用中间件，主要有：
|   |   |   |-- authorization // token鉴权中间件
|   |   |   |-- cors // cors、跨域中间件
|   |   |   |-- my_jwt // jwt 、token生成、校验等中间件
|   |   |   |-- operate_log // 操作审计日志中间件，自动记录用户操作日志
|   |   -- validator   // 接口请求参数验证器目录，用于校验用户请求参数是否符合要求
|   |   |   |-- api // 对应路由 routes/api.go 中的接口
|   |   |   |-- core // 参数验证器核心，实现数据绑定在上下文、约定所有参数验证器必须实现相同的接口函数。
|   |   |   |-- common // 公共验证器目录，用于校验公共参数是否符合要求
|   |   |   |   |-- register_validator // 将验证器函数注册在容器中，api、web 接口的验证器函数共用系统公共容器,api、web 分组中的接口参数相同，可以公用验证器 
|   |   |   |   |   |-- api_register_validator.go // 将api接口类的验证器函数注册在容器中
|   |   |   |   |   |-- web_register_validator.go // 将web接口类的验证器函数注册在容器中
|   |   |   |-- web // 对应路由 routes/web.go 中的接口
|   |-- grpc		// 开发grpc相关的目录
|   |   |-- client    // 开发 grpc 客户端
|   |   |-- server    // 开发 grpc 服务端
|   |-- model		// 数据库表模型
|   |   |-- base_model.go // 所有model 的基类
|   |   |-- users
|   |         |-- users.go   // 用户模型的 curd 接口
|   |   |-- xxxx   // 其他业务目录
|   |         |-- xxxx.go   // 其他业务模型的 curd 接口
|   |-- service  // 需要对数据库返回结果进行二次加工、处理的逻辑
|   |   |-- auth_post_members  // 岗位成员数据的二次处理
|   |         |-- xxxx.go   // 数据的二次加工、处理
|   |   |-- third-api  // 需要对接第三方api即接口请放置在该目录下
|   |         |-- xxxx.go   // 对接不同的第三方api接口、处理
|   |-- utils	// 第三方依赖包封装层
|       |-- gorm_v2  // gorm_v2 数据库操作库对接
|       |-- zap_factory // zap日志库对接
|       |-- yml_config // yaml操作库对接
|       |-- redis_factory // redis操作库对接
|       |-- websocket // websocket操作库对接
|       |-- response // 对外统一响应格式
|       |-- rabbitmq // rabbitmq操作库对接
|       |-- ... // 其他第三方依赖包的封装层
|-- bootstrap	// 项目启动初始化代码段
|     |-- init.go
|-- cmd			// 项目入口，分别为门户站点(api)、cli命令模式、web后端入口文件、grpc服务入口文件
|   |-- api //  适合开发门户网站接口,不需要鉴权，例如：企业官方接口、服务公共的网站接口，需要全部开放的业务形态。
|   |   |-- main.go  // main函数入口文件
|   |-- cli // 适合开发命令模式的可执行程序
|   |   |-- main.go   // main函数入口文件
|   |-- web // 适合开发cms等后台管理系统的接口，一般是要求严格鉴权认证、安全性高的接口
|       |-- main.go   // main函数入口文件
|   |-- grpc // 适合开发 grpc 后台服务
|       |-- main.go   // main函数入口文件
|-- command		// cli命令模式代码目录
|   |-- 
|-- config		// 项目、数据库参数配置
|   |-- config.yml   // 系统配置文件
|   |-- gorm_v2.yml  //本系统连接的数据库配置文件
|-- database  // 存放的是系统自带的数据库文件，提供了企业CMS开发所需要的基础通用功能数据库表，首次初始化项目时，导入该文件即可。
|-- docs		// 项目文档
|   |-- 
|-- go.mod
|-- go.sum
|-- public
|-- routers		// 后台和门户网站路由
|   |-- api.go  // 定义开放式的api路由
|   |-- web.go  // 定义后台管理系统(cms)的路由，一般是要求严格鉴权认证、安全性高的接口
|   |-- grpc.go  // 定义grpc服务的路由,针对需要高性能、比较底层的服务场景
|-- storage		// 日志、资源存储目录
|   |-- log
|   |-- app
-- test// 单元测试目录，主要测试被引入的地方库在本项目是否能够正常工作
    |--
```

- 4、一个基本的 web api 接口代码，后端主线流程如下：
本系统中绝大部分xxxx模块的接口开发方式、维护方式都是相同的，请参考用户模块(users)的全生命周期示例代码即可。

```code

 // 定义xxx业务，路由组，以用户路由组为例，参考路径：routers/web.go
users := backend.Group("users") 
↓ ↓ ↓ 
users.GET("/list", validatorFactory.Create(consts.ValidatorPrefix+"UsersList"))  // 定义用户列表接口
users.POST("/create", validatorFactory.Create(consts.ValidatorPrefix+"UsersInsert"))  // 定义用户创建接口
users.POST("/edit", validatorFactory.Create(consts.ValidatorPrefix+"UsersUpdate"))  // 定义用户更新接口
users.DELETE("/destroy", validatorFactory.Create(consts.ValidatorPrefix+"UsersDestroy"))  // 定义用户删除接口
↓ ↓ ↓ 
// 其中 validatorFactory.Create(consts.ValidatorPrefix+"UsersList") 是从容器中获取一个验证器函数，用于验证用户列表接口的请求参数。
// 请求参数验证器注册的相关代代码文件： app/http/validator/common/register_validator/web_register_validator.go
	// Users基本操作（CURD）
	key = consts.ValidatorPrefix + "UsersList"
	containers.Set(key, users.List{})
	key = consts.ValidatorPrefix + "UsersInsert"
	containers.Set(key, users.Insert{})
	key = consts.ValidatorPrefix + "UsersUpdate"
	containers.Set(key, users.Update{})
	key = consts.ValidatorPrefix + "UsersDestroy"
	containers.Set(key, users.Destroy{})
↓ ↓ ↓ 
请求参数验证器校验语法文件：
app/http/validator/web/users/list.go  // 被注册为 consts.ValidatorPrefix+"UsersList"
app/http/validator/web/users/insert.go  // 被注册为 consts.ValidatorPrefix+"UsersInsert"
app/http/validator/web/users/update.go  // 被注册为 consts.ValidatorPrefix+"UsersUpdate"
app/http/validator/web/users/destroy.go  // 被注册为 consts.ValidatorPrefix+"UsersDestroy"

↓ ↓ ↓ 
请求参数验证器校验通过后，调用控制器函数：
app/http/controller/web/users_controller.go
↓ ↓ ↓ 
调用控制器函数收集参数，继续调用 model 层的 curd 操作，将数据持久化到数据库中。
app/model/users/users.go   // 负责操作数据库 curd 操作，这里定义了程序操作数据库的sql语句信息，有关数据库的信息请通过 mcp  dbx连接，获取更多详细信息。

// 以上流程是从 http请求——>参数验证器校验——>控制器函数——>model 层的 curd 操作 的顺序介绍的，实际开发时，开发顺序往往倒序的：
首先，通过mcp dbx 连接数据库，具体的数据库名请通过 config/gorm_v2.yml 中的数据库配置确认、获取。
其次，在 model 层创建业务模型 xxxx ，例如：app/model/xxxx/curd.go，编写基本的curd 代码，
最后，编写控制器函数，和model层对接起来，继续将控制器对接到参数验证器，验证器对接到路由定义，即：model 层 -> controller 层 -> validator 层 -> router 层.

```

##  项目骨架集成的数据库表介绍

```database
// GinSkeleton 项目骨架的核心是为项目接口提供一个最简洁的开发底座，共开发者自己扩展其他应用，相关案例参见：ginskeleton-admin2 系列(https://gitee.com/daitougege/gin-skeleton-admin2-backend、https://gitee.com/daitougege/gin-skeleton-admin2-frontend)。 
// 以下表可以通过 mcp dbx 连接数据库(具体数据库请通过 项目根目录/config/gorm_v2.yml 中的数据库配置参数连接) ，查看完整的表字段信息，从而获取更加具体、准确的表功能描述。
// 当代码出现疑难杂症，除了代码层面的分析之外，搭配数据库表数据，就可以非常准确地分析、定位、排查、解决问题。

// 以用户为核心功能的数据库表
//1、 tb_users  系统用户表，负责创建需要登录本系统的全部用户信息。
//2、 tb_oauth_access_tokens  用户登录时系统颁发的token记录,注意：该表核心目的是复杂记录程序颁发的token，修改这里的token有效期是无效的，token的有效性是根据原始字符串每次计算获取的。
//3、 tb_auth_casbin_rule  该表负责记录接口授权规则，用于控制用户对接口的访问权限。


```


 ##  项目文档使用规则
 1、优先阅读本地文档、源代码了解核心。
 2、本项目也提供了在线文档，可以通过 mcp context7查看ginskeleton基线文档:https://www.yuque.com/xiaofensinixidaouxiang/bkfhct/mar1g7 。
 特别说明：在线文档内容比较多，更多偏重新手使用,帮助新开发者快速上手，实际开发时，优先参考本项目已经集成的模块代码，这样可以快速获得生产级代码开发能力。
 3、后端项目提供了本地 mcpserver: gs-mcp-api，可以生成整个项目接口文档，查询路由组、特定路由的出参、出参信息。
 4、此外通过本地 mcpserver：dbx 连接数据库也可以查询项目搭配的数据库表信息,以便深度将代码逻辑和数据库表数据打通，实现代码逻辑嗯哼数据库表数据之间的逻辑一致性,让业务链路完美闭环。

  ##  危险行为清单
  1、当用户的业务需求需要修改项目骨架底层基础通用功能代码时，必须谨慎、小心，请检查代码的兼容性，如果某个小需求会导致整个项目骨架通用代码大面积修改，必须明确告知用户风险点，修改底层基础通用代码永远不要列为首选方案。

  ## 新功能开发注意事项
  1、在保证完成用户功能的前提下，轻量级规划、设计架构，不针对未知需求设计各种复杂的架构，适当提供功能扩展性即可，合理控制边界。
  2、尽可能利用框架已集成的功能实现新功能，对于新的需求，功能开发，优先通过——https://pkg.go.dev/ 搜索go功能包，是否有相关的包可以直接利用，避免重复造轮子，避免从底层、从0开始实现。

## 关于项目技能文件(SKILL.md)说明  
如果涉及到具体业务的接口功能开发、追溯、链路分析等，请参考 [SKILL](./.trae/skills/后端api新接口开发-api接口调用链追踪/SKILL.md) 文件中的说明。


