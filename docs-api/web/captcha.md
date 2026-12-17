# captcha 创建一个验证码路由

<a id="get-captcha"></a>
### 接口名称：验证码业务，该业务无需专门校验参数，所以可以直接调用控制器
GET  /captcha/
鉴权：无需 token        入参类型：query

入参：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "验证码信息",  // 提示信息
  "data": {
    "id": "3ykAx2Bnw5CzsPWfY6kH",  // 验证码ID（每次请求动态生成）
    "img_url": "/captcha/3ykAx2Bnw5CzsPWfY6kH.png",  // 验证码图片地址
    "refresh": "/captcha/3ykAx2Bnw5CzsPWfY6kH.png?reload=1",  // 刷新验证码图片的地址（携带 reload=1 会重新生成图片）
    "verify": "/captcha/3ykAx2Bnw5CzsPWfY6kH/这里替换为正确的验证码进行验证",  // 校验验证码的接口地址（需将末尾中文提示替换为正确的验证码值）
  }  // 业务数据
}
```

出参格式示例：验证码每次请求动态生成（id、图片地址均会变化），以上仅为出参格式示例

<a id="get-captcha--captcha_id"></a>
### 接口名称：:captcha_id
GET  /captcha/:captcha_id
鉴权：无需 token        入参类型：query

入参：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

请求成功时直接返回 PNG 图片二进制流（响应头 Content-Type: image/png），无 JSON 响应体；参数无效时返回统一 JSON 错误，格式示例如下：

```json
{
  "code": -400350,  // 业务状态码
  "msg": "获取验证码：提交的验证码参数无效,请检查验证码ID以及文件名后缀是否完整",  // 提示信息
  "data": "",  // 业务数据
}
```

出参格式示例：验证码图片每次请求动态生成，以上仅为出参格式示例

<a id="get-captcha--captcha_id--captcha_value"></a>
### 接口名称：:captcha_value
GET  /captcha/:captcha_id/:captcha_value
鉴权：无需 token        入参类型：query

入参：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "验证码校验通过",  // 提示信息
  "data": "",  // 业务数据
}
```

出参格式示例：校验成功与失败均返回统一 JSON 结构（校验失败示例：code=-400355、msg=验证码校验失败），以上仅为出参格式示例

