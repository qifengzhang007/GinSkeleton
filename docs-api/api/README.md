# GinSkeleton 接口文档（api 入口）

> 推荐使用浏览器打开同目录下的 [index.html](index.html) 阅读（左侧树形导航，阅读体验更好）。

项目简介：GinSkeleton 基于gin路由包封装的后端Api接口骨架

MCP 名称：gs-mcp-api  
数据生成时间：2026-12-17 13:32:45

## 0、项目介绍

> 本章内容来自 docs-api/api/project-intro.md（手动维护，重新生成时不会被覆盖）

# 项目介绍

> 本章为手动维护内容：请直接编辑 docs-api/api/project-intro.md，重新生成接口文档时不会被覆盖。

## 基本信息

- 项目名称：
- 项目版本：
- 维护人员：
- 最近更新：

## 项目简介

（请在此简要描述项目的业务背景、服务对象与核心功能）

## 技术栈

- 后端：Go + Gin + GORM
- 数据库：MySQL
- 中间件：Redis、RabbitMQ

## 快速开始

（请描述如何启动服务、登录账号获取方式、访问地址等）

## 注意事项

（其他需要阅读者了解的信息，如：授权流程、部署要求等）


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
| 处理静态资源（不建议gin框架处理静态资源，参见 Public/readme.md 说明 ） | GET | /public/*filepath |  | [查看](root.md#get-public-*filepath) |

## 2、home 模拟一个首页路由

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| 第二个参数说明： | GET | /api/v1/home/news |  | [查看](home.md#get-api-v1-home-news) |

## 出参含义待补充清单

无，全部出参字段含义已补充。
