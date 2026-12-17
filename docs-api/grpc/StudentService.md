# StudentService PB 文件调用注册函数，将grpc与业务service进行绑定、注册 1.注册 StudentSer…

<a id="grpc-studentservice-getstudentinfo"></a>
### 接口名称：GetStudentInfo
GRPC  /StudentService/GetStudentInfo
鉴权：无需 token        入参类型：form-data

入参：

无参数验证器（直接调用控制器，无表单参数定义）

出参：

```json
{
  "code": 200,  // 业务状态码
  "msg": "Success",  // 提示信息
  "data": "",  // 业务数据
}
```

出参来源：统一模板（写操作接口，未真实执行）

