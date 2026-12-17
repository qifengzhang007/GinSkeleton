## 这是什么?
-   1.这是一个基于go语言gin框架的web项目骨架，专注于前后端分离的业务场景,其目的主要在于将web项目主线逻辑梳理清晰，最基础的东西封装完善，开发者更多关注属于自己的的业务即可。
-   2.本项目骨架封装了以`tb_users`表为核心的全部功能（主要包括用户相关的接口参数验证器、注册、登录获取token、刷新token、CURD以及token鉴权等），开发者拉取本项目骨架，在此基础上就可以快速开发自己的项目。
-   3.<font color=#FF4500>本项目骨架请使用 `master` 分支版本即可, 该分支是最新稳定分支 </font>.
-   4.<font color=#FF4500>本项目骨架从V1.4.00开始，要求go语言版本必须 >=1.15，才能稳定地使用gorm v2读写分离方案.</font>
-   5.该版本定位为主线版本,总体追求简洁、无界面，没有太多的业务逻辑，适合开发者自己随意扩展.

### [GinSkeleton 新版在线文档](https://www.yuque.com/xiaofensinixidaouxiang/bkfhct/mar1g7)
- 1.我们花费了极大的精力编写了非常完整、高质量的文档,初学者优先从如何使用学起, 成熟的开发者可以与我们一起研究 gin 内核源码,成为 gin 框架的高级开发.
- 2.学习 GinSkeleton 您只需要关注主线即可,我们没有创造太多新的语法,只要您会使用 gin 就可以迅速上手 Ginskeleton .
- 3、配置文件目录：./config/ 可以对项目细节进行配置,此外还需要执行数据库创建脚本：./database/xxx.sql 。
- 4、本项目目前适配了 Trae ,在使用功能该编辑器前，事先安装dbx数据库客户端，配置好mcpserver:dbx。
- 5、同时在 Trae 中根据 [docs-api-mcp](./docs-api-mcp/trae-set-mcp-guide.md) 目录下指导，配置 gs-mcp-api。
- 6、完成以上配置后，使用 Trae 开发,全程可以使用自然语言无障碍开发。

[旧文档入口](./ReadMEBak.md)


###  ginskeleton 路由跳转插件
- ginskeleton 的路由是基于容器加载的，需要安装插件才能实现快速跳转.
- 安装步骤：https://www.yuque.com/xiaofensinixidaouxiang/bkfhct/ngfzv1


### [点击进入 GinSkeleton-Admin2 系统](https://www.yuque.com/xiaofensinixidaouxiang/qmanaq/qmucb4)
- admin 系统集成界面, 定位快速开发业务方向, 可以在不需要修改一行代码的情况下，快速进入业务开发模式.  
![Admin2全栈开发/垂直开发全新模式](./docs-api/images/gs-mcp-api.jpg)




#### V 1.7.0 2026-12-17（最新版本）
**更新**
- 1.更新依赖包至最新版本。   
- 2.redis底层库替换，新版本支持单库、哨兵模式、集群模式。  
- 3、项目入口扩展至三个：api、web、grcp。  
- 4、增加接口生成+mcpserver: gs-mcp-api, 可以生成整个项目的接口文档，为 Trae 提供各种查询功能，人只需要和 Trae 交互即可。
