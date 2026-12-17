# home 模拟一个首页路由

<a id="get-api-v1-home-news"></a>
### 接口名称：第二个参数说明：
GET  /api/v1/home/news
鉴权：无需 token        入参类型：query

入参：

| 字段名称 | 类型 | 入参类型 | 是否必填 | 示例值 | 字段含义解释 |
| --- | --- | --- | --- | --- | --- |
| newsType | string | query | 是 | 示例内容 |  |
| page | float64 | query | 否 | 1 |  |
| limit | float64 | query | 否 | 1 |  |

入参示例（query）：

```json
{
  "limit": 1,
  "newsType": "示例内容",
  "page": 1
}
```

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "ok",  // 提示信息
  "data": {
    "content": "门户新闻内容001",  // 新闻内容
    "limit": 1,  // 每页条数
    "newsType": "示例内容",  // 新闻类型（对应入参 newsType）
    "page": 1,  // 页码
    "referer": "",  // 请求来源页面地址（请求头 Referer）
    "title": "门户首页公司新闻标题001",  // 新闻标题
    "userIp": "127.0.0.1",  // 客户端IP
  }  // 业务数据
}
```

出参来源：真实采样（2026-12-17 13:32:45）

