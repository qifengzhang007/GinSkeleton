# 项目介绍

- 1、GinSkeleton 接口文档由  gs-mcp-api 生成，当前文件主要用于介绍的基本信息、以及接口的使用方式，注意事项等.
- 2、当前文件不会二次覆盖，因此个性化的内容请手动在这里编辑。

## 基本信息

- 项目名称：GinSkeleton
- 项目版本：1.7.0
- 最近更新：2026-12-17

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


