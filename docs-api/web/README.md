# GinSkeleton 接口文档（web 入口）

> 推荐使用浏览器打开同目录下的 [index.html](index.html) 阅读（左侧树形导航，阅读体验更好）。

项目简介：GinSkeleton 基于gin路由包封装的后端Api接口骨架

MCP 名称：gs-mcp-api  
数据生成时间：2026-12-17 14:51:10

## 0、项目介绍

> 本章内容来自 docs-api/web/project-intro.md（手动维护，重新生成时不会被覆盖）

# 项目介绍

- 1、GinSkeleton 接口文档由  gs-mcp-api 生成，当前文件主要用于介绍的基本信息、以及接口的使用方式，注意事项等.
- 2、当前文件不会二次覆盖，因此个性化的内容请手动在这里编辑。

## 基本信息

- 项目名称：GinSkeleton
- 项目版本：1.7.0
- 最近更新：2026-12-217

## 接口主要分为鉴权类和非鉴权类

### 鉴权类接口都需要在请求头中添加 Authorization 字段，值为 Bearer + 令牌 。
> 文档中后续涉及到需要鉴权的接口，都按照如下格式提交header参数. 

- 1、例如用户列表查询： /admin/users/list 。  

GET，/admin/users/list   。
Header 头中 Authorization 字段值格式：Bearer+(空格)+(token), 这个是行业标准。

| 参数字段 | 参数属性 | 类型 | 说明 | 默认值 |
| --- | --- | --- | --- | --- |
| Authorization | Headers | string | 必填 | Bearer eyJhbG... |
| Accept | Headers | string | 其他参数示例 | application/json |




## 一、接口授权说明

### 1.1 获取验证码

GET /captcha/  返回验证码 id 与图片地址，登录前必须先获取。

### 1.2 登录获取 token

POST /admin/users/login  表单：captcha_id、captcha_value、user_name、pass

### 1.3 请求携带 token

Header  Authorization: Bearer <token>，有效期 28800 秒

### 1.4 刷新 token

POST /admin/users/refreshtoken，过期后 86400 秒内可用旧 token 换新 token

### 1.5 接口权限

按用户所属组织机构节点 + 接口路径 + 请求方式校验（casbin），无权限返回 HTTP 405。

### 1.6 统一响应格式与错误码

`{"code":200,"msg":"Success","data":{}}`；200 成功、401 token 失效、405 无接口权限、400 参数校验失败。

## 1、root 

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| GET | GET | / |  | [查看](root.md#get-) |
| 处理静态资源（不建议gin框架处理静态资源，参见 public/readme.md 说明 ） | GET | /public/*filepath |  | [查看](root.md#get-public-*filepath) |

## 2、captcha 创建一个验证码路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 验证码业务，该业务无需专门校验参数，所以可以直接调用控制器 | GET | /captcha/ |  | [查看](captcha.md#get-captcha) |
| :captcha_id | GET | /captcha/:captcha_id |  | [查看](captcha.md#get-captcha--captcha_id) |
| :captcha_value | GET | /captcha/:captcha_id/:captcha_value |  | [查看](captcha.md#get-captcha--captcha_id--captcha_value) |

## 3、admin 创建一个后端接口路由组

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 创建一个websocket,如果ws需要账号密码登录才能使用，就写在需要鉴权的分组，这里暂定是开放式… | GET | /admin/ws |  | [查看](admin.md#get-admin-ws) |

## 4、users 用户组路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 关于路由的第二个参数用法说明 | POST | /admin/users/register |  | [查看](users.md#post-admin-users-register) |
| 不需要验证码即可登陆 | POST | /admin/users/login |  | [查看](users.md#post-admin-users-login) |
| 刷新token，当过期的token在允许失效的延长时间范围内，用旧token换取新token | POST | /admin/users/refreshtoken |  | [查看](users.md#post-admin-users-refreshtoken) |
| 查询 ，这里的验证器直接从容器获取，是因为程序启动时，将验证器注册在了容器，具体代码位置：App/H… | GET | /admin/users/list |  | [查看](users.md#get-admin-users-list) |
| 新增 | POST | /admin/users/create |  | [查看](users.md#post-admin-users-create) |
| 更新 | POST | /admin/users/edit |  | [查看](users.md#post-admin-users-edit) |
| 删除 | POST | /admin/users/delete |  | [查看](users.md#post-admin-users-delete) |

## 5、upload 文件上传公共路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| files | POST | /admin/upload/files |  | [查看](upload.md#post-admin-upload-files) |

## 出参含义待补充清单

无，全部出参字段含义已补充。
