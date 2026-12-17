# users 用户组路由

<a id="post-admin-users-register"></a>
### 接口名称：关于路由的第二个参数用法说明
POST  /admin/users/register
鉴权：无需 token

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |
| phone | string | form-data | 否 |  |  |
| card_no | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "card_no": "",
  "pass": "示例内容",
  "phone": "",
  "user_name": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-login"></a>
### 接口名称：不需要验证码即可登陆
POST  /admin/users/login
鉴权：无需 token

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "pass": "示例内容",
  "user_name": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-refreshtoken"></a>
### 接口名称：刷新token，当过期的token在允许失效的延长时间范围内，用旧token换取新token
POST  /admin/users/refreshtoken
鉴权：无需 token

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| token | string | form-data | 是 | 示例内容 |  |

入参示例（form-data）：

```json
{
  "token": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="get-admin-users-list"></a>
### 接口名称：查询 ，这里的验证器直接从容器获取，是因为程序启动时，将验证器注册在了容器，具体代码位置：App/H…
GET  /admin/users/list
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - query - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | query | 是 | 示例内容 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "page": 1,
  "user_name": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": {
    "counts": 3,  // 查询结果总条数
    "list": [
      {
        "created_at": "2023-08-24 14:19:17",  // 创建时间
        "id": 1,  // 主键ID
        "last_login_ip": "127.0.0.1",  // 最近一次登录IP
        "phone": "13639917247",  // 手机号
        "real_name": "postg0056",  // 真实姓名
        "status": 1,  // 状态
        "token": "",  // 访问令牌
        "updated_at": "2023-08-24 14:19:17",  // 更新时间
        "user_name": "admin0814",  // 用户账号
      }
    ]  // 用户列表
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-17 14:51:10）

<a id="post-admin-users-create"></a>
### 接口名称：新增
POST  /admin/users/create
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |
| real_name | string | form-data | 是 | 示例内容 |  |
| phone | string | form-data | 是 | 示例内容 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "pass": "示例内容",
  "phone": "示例内容",
  "real_name": "示例内容",
  "remark": "",
  "user_name": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-edit"></a>
### 接口名称：更新
POST  /admin/users/edit
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| user_name | string | form-data | 是 | 示例内容 |  |
| pass | string | form-data | 是 | 示例内容 |  |
| id | float64 | form-data | 是 | 1 |  |
| real_name | string | form-data | 是 | 示例内容 |  |
| phone | string | form-data | 是 | 示例内容 |  |
| remark | string | form-data | 否 |  |  |

入参示例（form-data）：

```json
{
  "id": 1,
  "pass": "示例内容",
  "phone": "示例内容",
  "real_name": "示例内容",
  "remark": "",
  "user_name": "示例内容"
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

<a id="post-admin-users-delete"></a>
### 接口名称：删除
POST  /admin/users/delete
鉴权：Header 需要 token 鉴权，参考项目介绍提供的鉴权示例

入参类型 - form-data - 示例：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| id | float64 | form-data | 是 | 1 |  |

入参示例（form-data）：

```json
{
  "id": 1
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

