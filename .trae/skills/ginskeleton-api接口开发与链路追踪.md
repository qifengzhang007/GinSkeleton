---
name: 后端api新接口开发、api接口调用链追踪
description: 当用户需要新开发后端api接口，或者修改、升级已有api接口功能，请参考本文档提供的信息，可以快速锁定具体的接口调用链代码
---

# 1、api接口调用链追踪/查看、修改、优化等，快速定位代码调用链
接口通过浏览器访问以后的执行顺序： 
(请求)api路由 -> 表单参数验证器 -> 控制器(调度作用) ->  model层(操作数据库)、[service层(二次加工处理mode结果)]——>控制器响应。
按照以上顺序可以快速追踪具体的接口调用链代码。
一次 request ——> response 的核心节点调用链示例如下：
```code
//1.简单场景
 api路由 ->表单参数验证器（包含参数验证器的注册、定义语法） -> 控制器 -> model层返回结果 ——> 控制器响应。

2.稍微复杂场景
 api路由 ->表单参数验证器 -> 控制器 -> model层返回结果 ——> service层二次加工处理mode结果——> 控制器响应。

3.以简单场景为例(查询用户列表接口)，请参考具体示例代码，routers/web.go 中的代码：
users := backend.Group("users"){  // 创建业务模块的路有分组
  users.GET("list", validatorFactory.Create(consts.ValidatorPrefix+"UsersList"))  // 路由定义
}
↓ ↓ ↓
（路径：app/http/validator/common/register_validator/web_register_validator.go）  // 验证器注册
key = consts.ValidatorPrefix + "UsersList"  // 注册查询接口的参数验证器
containers.Set(key, users.List{})
key = consts.ValidatorPrefix + "UsersInsert" // 注册新增接口的参数验证器
containers.Set(key, users.Insert{})
↓ ↓ ↓
app/http/validator/web/users/insert.go  // 验证器定义
↓ ↓ ↓
app/http/controller/web/users_controller.go  // 控制器定义
↓ ↓ ↓
app/model/users/users.go // model层定义，操作数据库，例如：curd 操作对接数据库表等。
↓ ↓ ↓
针对CURD等绝大部分场景，接口的新增、更新、删除返回的数格式如下：

//  curd - 查询接口的返回格式
```json

{
    "code": 200,
    "data": {
        "count": 1,
        "data": [
            {  (业务字段) }
           
        ]
    },
    "msg": "Success"
}
```

//  curd - 新增/修改/删除 接口的返回格式
```json

{"code":200,"data":"","msg":"Success"}

```


对于curd之外的接口，需要根实际业务难易程度、复杂度，基于curd接口模式进行扩展即可。