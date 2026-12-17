# GinSkeleton 接口文档（grpc 入口）

> 推荐使用浏览器打开同目录下的 [index.html](index.html) 阅读（左侧树形导航，阅读体验更好）。

项目简介：GinSkeleton 基于gin路由包封装的后端Api接口骨架

MCP 名称：gs-mcp-api  
数据生成时间：2026-12-17 14:51:12

## 0、项目介绍

> 本章内容来自 docs-api/grpc/project-intro.md（手动维护，重新生成时不会被覆盖）

# 项目介绍

> 本章为手动维护内容：请直接编辑 docs-api/grpc/project-intro.md，重新生成接口文档时不会被覆盖。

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


## 1、StudentService PB 文件调用注册函数，将grpc与业务service进行绑定、注册 1.注册 StudentSer…

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| GetStudentInfo | GRPC | /StudentService/GetStudentInfo |  | [查看](StudentService.md#grpc-studentservice-getstudentinfo) |

## 2、UserService 2.注册 UserService示例服务  -  这是一种比较复杂的底层消息处理方式，一般用于开基础…

| 接口 | 方法 | 路径 | 说明 | 详情 |
| --- | --- | --- | --- | --- |
| GetUserInfo | GRPC | /UserService/GetUserInfo |  | [查看](UserService.md#grpc-userservice-getuserinfo) |
| GetItem | GRPC | /UserService/GetItem |  | [查看](UserService.md#grpc-userservice-getitem) |

## 出参含义待补充清单

无，全部出参字段含义已补充。
