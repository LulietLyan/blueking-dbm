# 蓝鲸数据库管理平台 (BlueKing DBM) 项目架构分析

> 文档生成时间：2026-06-26
> 作者：AI 辅助分析

---

## 目录

- [一、项目概述](#一项目概述)
- [二、整体架构](#二整体架构)
- [三、项目目录结构](#三项目目录结构详解)
- [四、dbm-ui 模块详解](#四dbm-ui-模块详解python-后端--vue-前端)
- [五、dbm-services 模块详解](#五dbm-services-模块详解go-微服务)
- [六、helm-charts 部署模块](#六helm-charts-部署模块)
- [七、技术栈总结](#七技术栈总结)
- [八、数据流转示意](#八数据流转示意)

---

## 一、项目概述

**BlueKing DBM** 是腾讯蓝鲸社区开源的**数据库管理平台**，集成了 **MySQL、Redis、MongoDB、ES、Kafka、HDFS、InfluxDB、Pulsar、Oracle、SQL Server、Riak** 等多种数据库组件的全生命周期管理。

### 项目基本信息

| 项目属性 | 说明 |
|---------|------|
| 开源协议 | MIT |
| 开发语言 | Python (Django)、Go、TypeScript (Vue) |
| 前端框架 | Vue 3 + Vite |
| 后端框架 | Django + Django REST Framework + Celery |
| 微服务 | Go 微服务集群 |
| 部署方式 | Docker + Kubernetes + Helm |
| 官方仓库 | https://github.com/TencentBlueKing/blueking-dbm |

---

## 二、整体架构

项目采用**前后端分离 + 微服务**的分层架构设计：

```
┌─────────────────────────────────────────────────────────────────────┐
│                          前端层 (Frontend)                         │
│                    dbm-ui/frontend (Vue 3 + Vite)                 │
└─────────────────────────────────────────────────────────────────────┘
                                 ↓ REST API
┌─────────────────────────────────────────────────────────────────────┐
│                      Python 后端层 (Django)                        │
│                   dbm-ui/backend (Django + Celery)                │
│   ┌──────────┬──────────┬──────────┬──────────┬──────────┐        │
│   │ db_meta  │db_monitor│configuration│  ticket  │  flow   │        │
│   └──────────┴──────────┴──────────┴──────────┴──────────┘        │
└─────────────────────────────────────────────────────────────────────┘
                                 ↓ gRPC/HTTP
┌─────────────────────────────────────────────────────────────────────┐
│                      Go 微服务层 (dbm-services)                    │
│  ┌─────────┬─────────┬─────────┬─────────┬─────────┬─────────┐   │
│  │ db-config│ db-ha   │db-resource│ db-dns  │k8s-dbs │ bigdata │   │
│  └─────────┴─────────┴─────────┴─────────┴─────────┴─────────┘   │
│  ┌─────────┬─────────┬─────────┬─────────┬─────────┬─────────┐   │
│  │  mysql  │  redis  │ mongodb │ oracle  │sqlserver│  riak  │   │
│  └─────────┴─────────┴─────────┴─────────┴─────────┴─────────┘   │
└─────────────────────────────────────────────────────────────────────┘
                                 ↓
┌─────────────────────────────────────────────────────────────────────┐
│                       Kubernetes 部署层                             │
│                    helm-charts/bk-dbm                              │
└─────────────────────────────────────────────────────────────────────┘
```

### 架构分层说明

| 层级 | 技术栈 | 职责 |
|------|--------|------|
| **前端层** | Vue 3 + TypeScript + Vite | 用户界面、交互逻辑 |
| **Python 后端层** | Django + DRF + Celery | 业务逻辑、工单流程、监控告警 |
| **Go 微服务层** | Go + gRPC | 高性能数据库操作、资源管理 |
| **部署层** | K8s + Helm | 容器化部署、服务编排 |

---

## 三、项目目录结构详解

### 项目根目录结构

```
blueking-dbm/
├── dbm-ui/              # 主应用模块（Python 后端 + Vue 前端）
├── dbm-services/        # Go 微服务集合
├── helm-charts/         # Kubernetes 部署配置（Helm Charts）
├── docs/                # 项目文档
├── readme.md            # 项目说明文档
└── .github/             # GitHub Actions CI/CD 配置
```

| 目录/文件 | 作用 |
|-----------|------|
| `dbm-ui/` | **主应用模块**：包含 Python 后端（Django）和前端（Vue.js） |
| `dbm-services/` | **Go 微服务集合**：各数据库类型的后台服务 |
| `helm-charts/` | **K8s 部署配置**：使用 Helm 进行容器化部署 |
| `docs/` | 项目文档、API 文档、资源文件 |
| `readme.md` | 项目说明文档 |

---

## 四、dbm-ui 模块详解（Python 后端 + Vue 前端）

### 4.1 dbm-ui/backend - Django 后端

这是项目的**核心后端**，采用 Django + Django REST Framework + Celery 架构。

#### 4.1.1 核心业务模块

| 模块 | 目录 | 功能说明 |
|------|------|----------|
| **db_meta** | `db_meta/` | **元数据管理**：数据库集群、实例、主机等元数据的增删改查 |
| **db_monitor** | `db_monitor/` | **监控告警**：数据库监控规则、告警策略配置 |
| **configuration** | `configuration/` | **配置管理**：数据库个性化配置、版本管理 |
| **ticket** | `ticket/` | **工单系统**：数据库变更工单的流程审批 |
| **flow** | `flow/` | **流程编排**：数据库操作的流程引擎 |
| **db_event** | `db_event/` | **事件管理**：数据库事件消费和处理 |
| **db_report** | `db_report/` | **报表统计**：数据库容量、性能等报表 |
| **db_package** | `db_package/` | **包管理**：数据库软件包版本管理 |
| **db_proxy** | `db_proxy/` | **代理层**：数据库访问代理配置 |
| **db_periodic_task** | `db_periodic_task/` | **定时任务**：周期性数据库运维任务 |
| **db_dirty** | `db_dirty/` | **数据清洗**：脏数据管理 |
| **db_services** | `db_services/` | **服务管理**：数据库服务实例管理 |
| **iam_app** | `iam_app/` | **权限管理**：接入蓝鲸 IAM 权限体系 |

#### 4.1.2 公共基础模块

| 模块 | 目录 | 功能说明 |
|------|------|----------|
| **bk_web** | `bk_web/` | Web 通用组件：中间件、异常处理器、分页、渲染器 |
| **components** | `components/` | **第三方系统集成**：与蓝鲸其他平台（CC、JOB、SOPS 等）的 API 对接 |
| **core** | `core/` | 核心工具：加密、存储、通知、翻译等 |
| **utils** | `utils/` | 通用工具函数 |
| **env** | `env/` | 环境变量配置管理 |

#### 4.1.3 components 第三方集成

`components/` 目录负责与蓝鲸生态其他平台的集成：

```
components/
├── cc/           # 蓝鲸配置平台(CMDB) API
├── job/          # 蓝鲸作业平台 API
├── sops/         # 标准运维 API
├── bklog/        # 日志平台 API
├── bkmonitorv3/  # 监控平台 API
├── cmsi/         # 消息通知 API
├── gse/          # GSE 管控平台 API
├── itsm/         # ITSM 服务管理 API
└── dbconfig/     # DB-Config 服务 API
```

### 4.2 dbm-ui/frontend - Vue 3 前端

采用 **Vue 3 + TypeScript + Vite** 构建的现代前端应用。

#### 4.2.1 前端目录结构

| 目录 | 功能说明 |
|------|----------|
| `src/views/` | 页面视图组件（各数据库管理页面） |
| `src/components/` | 通用组件（80+ 个自定义组件） |
| `src/services/` | API 服务层（与后端对接） |
| `src/stores/` | 状态管理（Pinia） |
| `src/router/` | 路由配置 |
| `src/layout/` | 页面布局组件 |
| `src/hooks/` | 组合式函数（Composition API） |
| `src/types/` | TypeScript 类型定义 |

#### 4.2.2 特色组件

| 组件 | 说明 |
|------|------|
| `db-editor/` | SQL 编辑器组件 |
| `db-log/` | 日志展示组件 |
| `db-table/` | 增强表格组件 |
| `cluster-selector/` | 集群选择器 |
| `instance-selector/` | 实例选择器 |
| `ticket-detail/` | 工单详情展示 |

---

## 五、dbm-services 模块详解（Go 微服务）

这是项目的**高性能后台服务层**，采用 Go 语言开发，按功能拆分为多个独立微服务。

### 5.1 公共基础服务 (common/)

| 服务 | 目录 | 功能说明 |
|------|------|----------|
| **db-config** | `common/db-config/` | **数据库配置服务**：管理数据库实例配置、参数模板 |
| **db-ha** | `common/dbha/` | **高可用服务**：数据库主从切换、故障自愈 |
| **dbha-v2** | `common/dbha-v2/` | 新一代高可用服务（重构版） |
| **db-resource** | `common/db-resource/` | **资源服务**：数据库资源池管理、主机分配 |
| **db-dns** | `common/db-dns/` | **DNS 服务**：数据库域名解析管理 |
| **db-event-consumer** | `common/db-event-consumer/` | **事件消费**：消费数据库变更事件 |
| **bkdata-kafka-consumer** | `common/bkdata-kafka-consumer/` | **Kafka 消费**：消费蓝鲸数据平台的 Kafka 消息 |
| **dbm-backup-server** | `common/dbm-backup-server/` | **备份服务**：数据库备份调度 |
| **db-mcp-server** | `common/db-mcp-server/` | **MCP 协议服务**：Model Context Protocol 支持 |
| **go-pubpkg** | `common/go-pubpkg/` | **公共包**：Go 公共库（日志、加密、MySQL 工具等） |
| **reverseapi** | `common/reverseapi/` | **反向 API**：API 反向代理 |

### 5.2 数据库类型服务

| 数据库类型 | 目录 | 包含服务 |
|-----------|------|----------|
| **MySQL** | `mysql/` | `db-partition`（分区管理）、`db-priv`（权限管理）、`db-remote-service`（远程服务）、`db-simulation`（仿真）、`db-tools`（工具）、`slow-query-parser-service`（慢查询解析） |
| **Redis** | `redis/` | `db-tools/`、`redis-dts/`（数据传输服务） |
| **MongoDB** | `mongodb/` | `db-tools/` |
| **Oracle** | `oracle/` | `db-tools/` |
| **SQL Server** | `sqlserver/` | `db-tools/` |
| **Riak** | `riak/` | `db-tools/` |
| **BigData** | `bigdata/` | `dbactuator/`（大数据操作执行器） |
| **K8s DBs** | `k8s-dbs/` | **Kubernetes 数据库**：容器化数据库的 Operator 实现 |

---

## 六、helm-charts 部署模块

### 6.1 概述

`helm-charts/` 目录使用 **Helm** 进行 Kubernetes 部署，包含所有微服务的容器化配置。

### 6.2 主要 Chart 子模块

| Chart | 说明 |
|-------|------|
| `bk-dbm/` | 主 Chart，包含所有子 Chart 的依赖 |
| `dbm/` | Django 主应用 |
| `db-celery-service/` | Celery 异步任务服务 |
| `dbconfig/` | DB-Config 服务 |
| `db-resource/` | 资源服务 |
| `db-ha/` | 高可用服务 |
| `db-dns/` & `db-dns-api/` | DNS 服务 |
| `k8s-dbs/` | K8s 数据库 Operator |
| `grafana/` | 监控可视化 |
| `backup-server/` & `backup-consumer/` | 备份服务 |
| `dbpartition/` | 分区管理服务 |
| `dbpriv/` | 权限管理服务 |

---

## 七、技术栈总结

| 层级 | 技术栈 |
|------|--------|
| **前端** | Vue 3、TypeScript、Vite、Pinia、Element Plus (蓝鲸风格) |
| **Python 后端** | Django、Django REST Framework、Celery、MySQL、Redis |
| **Go 微服务** | Go、gRPC、Kubernetes Operator |
| **消息队列** | Kafka、Celery (Redis/RabbitMQ) |
| **监控** | Prometheus、Grafana |
| **部署** | Docker、Kubernetes、Helm |
| **CI/CD** | GitHub Actions、预提交钩子 |

---

## 八、数据流转示意

```
用户 → Vue 前端 → Django API → Celery 异步任务
                              ↓
                         Go 微服务集群
                              ↓
                    ┌─────────┴─────────┐
                    ↓                   ↓
               数据库实例            Kafka 消息队列
                    ↓                   ↓
              Prometheus 采集     事件消费处理
                    ↓
                Grafana 展示
```

---

## 九、附录

### 9.1 相关链接

- 项目仓库：https://github.com/TencentBlueKing/blueking-dbm
- 蓝鲸社区：https://bk.tencent.com/

### 9.2 文档维护

本文档将持续更新，后续分析报告将保存在 `docs/analysis/` 目录下。

| 文档名称 | 说明 |
|---------|------|
| `project-architecture.md` | 项目整体架构分析（本文档） |
| *待补充* | 各模块详细设计文档 |
| *待补充* | API 接口文档 |
| *待补充* | 部署运维文档 |
