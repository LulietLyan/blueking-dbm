# DBM-UI Backend 后端架构详细分析

## 1. 概述

DBM-UI 后端是基于 Django + Django REST Framework (DRF) 构建的数据库管理平台后端服务。它采用分层架构设计，通过 Flow 流程引擎实现复杂的数据库运维操作编排，通过 Ticket 工单系统实现运维操作的审批和流程管理。

## 2. 整体架构图

```
┌─────────────────────────────────────────────────────────────────────────┐
│                          前端 (Vue 3)                                  │
└────────────────────────────────┬────────────────────────────────────────┘
                                 │ HTTP/REST API
┌────────────────────────────────▼────────────────────────────────────────┐
│                      Django + DRF API Layer                            │
│  ┌─────────────────────────────────────────────────────────────────┐  │
│  │  URL Router (urls.py) → ViewSets → Serializers → Responses     │  │
│  └─────────────────────────────────────────────────────────────────┘  │
└────────────────────────────────┬────────────────────────────────────────┘
                                 │
┌────────────────────────────────▼────────────────────────────────────────┐
│                         Business Logic Layer                             │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────────────────────┐ │
│  │   Ticket     │  │    Flow      │  │   DB Services              │ │
│  │  (工单系统)   │  │  (流程引擎)  │  │   (数据库服务)              │ │
│  └──────────────┘  └──────────────┘  └─────────────────────────────┘ │
└────────────────────────────────┬────────────────────────────────────────┘
                                 │
┌────────────────────────────────▼────────────────────────────────────────┐
│                      External Services Layer                             │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────────────────────┐ │
│  │  dbm-service │  │     BK       │  │   DB Meta                  │ │
│  │  (k8s-dbs)  │  │   (蓝鲸)     │  │   (元数据管理)              │ │
│  └──────────────┘  └──────────────┘  └─────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘
```

## 3. 目录结构与模块说明

### 3.1 顶层目录结构

```
dbm-ui/backend/
├── urls.py                    # 主路由配置
├── settings/                  # Django 配置
├── db_services/              # 数据库服务模块 (核心业务)
├── ticket/                   # 工单系统模块
├── flow/                     # 流程引擎模块
├── configuration/            # 配置管理模块
├── db_meta/                  # 数据库元数据模块
├── iam_app/                 # 权限管理模块
├── components/               # 外部服务调用组件
├── bk_web/                  # Web 基础功能
├── core/                     # 核心功能模块
├── db_monitor/               # 监控相关
├── db_event/                 # 事件相关
├── db_proxy/                 # 代理服务
├── db_package/               # 安装包管理
└── utils/                    # 工具函数
```

### 3.2 核心模块详解

#### 3.2.1 db_services (数据库服务模块)

这是最核心的业务模块，按功能和技术栈分为多个子模块：

```
db_services/
├── mysql/                    # MySQL 相关服务
├── redis/                    # Redis 相关服务
├── mongodb/                  # MongoDB 相关服务
├── kubernetes/               # K8s 数据库服务 (Qdrant 等)
│   └── qdrant/              # Qdrant 向量数据库
│       ├── views.py          # API 视图
│       ├── urls.py           # 路由配置
│       ├── yasg_slz.py      # 序列化器和 API 文档
│       ├── query.py          # 查询逻辑
│       └── constants.py      # 常量定义
├── bigdata/                  # 大数据相关 (Kafka, ES, HDFS 等)
├── oracle/                   # Oracle 相关服务
├── sqlserver/                # SQL Server 相关服务
├── cmdb/                     # CMDB 集成
├── user/                     # 用户管理
├── group/                    # 用户组管理
├── dbconfig/                 # 数据库配置管理
├── cluster_entry/            # 集群入口管理
├── dbresource/               # 数据库资源管理
├── partition/                # 分区管理
├── ipchooser/                # IP 选择器
├── taskflow/                 # 任务流管理
├── risk_memo/                # 风险备忘录
├── version/                  # 版本管理
├── dbbase/                   # 数据库基础功能
├── quick_search/              # 快速搜索
├── tag/                      # 标签管理
└── plugin/                   # 插件管理
```

**核心功能：**
- 提供各种数据库类型的管理 API
- 处理数据库的 CRUD 操作
- 提供数据库相关的查询和统计功能
- 处理数据库的配置管理

#### 3.2.2 ticket (工单系统模块)

工单系统是 DBM 的核心流程管理机制：

```
ticket/
├── models.py                 # 工单数据模型
├── urls.py                   # 工单路由
├── views.py                  # 工单视图
├── constants.py              # 工单常量
├── exceptions.py              # 异常定义
├── builders/                 # 工单构建器 (核心)
│   ├── __init__.py          # Builder 基类和工厂类
│   ├── base.py              # 基础构建器
│   ├── common/              # 通用构建器
│   ├── mysql/               # MySQL 工单构建器
│   ├── redis/               # Redis 工单构建器
│   ├── mongodb/             # MongoDB 工单构建器
│   ├── qdrant/              # Qdrant 工单构建器
│   └── ...                  # 其他数据库类型
└── flows/                    # 工单流程定义
```

**核心概念：**

1. **TicketFlowBuilder (工单流程构建器)**
   - 定义工单的完整流程
   - 支持审批、人工确认、资源申请、执行等节点
   - 使用 Builder 模式构建复杂流程

2. **BuilderFactory (构建器工厂)**
   - 注册和管理所有工单类型的构建器
   - 提供统一的工单创建入口
   - 支持工单类型的动态注册

3. **FlowParamBuilder (流程参数构建器)**
   - 将单据详情转换为 Flow 流程参数
   - 定义流程启动函数和控制逻辑

#### 3.2.3 flow (流程引擎模块)

流程引擎负责编排和执行复杂的数据库运维操作：

```
flow/
├── engine/                   # 流程引擎核心
│   ├── bamboo/              # Bamboo 流程引擎
│   │   ├── scene/          # 流程场景定义
│   │   │   ├── qdrant/    # Qdrant 流程场景
│   │   │   ├── mysql/      # MySQL 流程场景
│   │   │   └── ...
│   │   ├── controller/     # 流程控制器
│   │   └── builder.py      # 流程构建器
│   └── pipeline/            # Pipeline 引擎
├── plugins/                  # 流程插件
│   └── components/         # 流程组件
│       ├── collections/     # 组件集合
│       │   ├── qdrant/     # Qdrant 组件
│       │   ├── mysql/       # MySQL 组件
│       │   └── ...
│       └── common/          # 通用组件
├── utils/                    # 流程工具
│   └── qdrant/             # Qdrant 工具
└── models.py                # 流程数据模型
```

**核心概念：**

1. **Controller (控制器)**
   - 定义各种数据库操作的流程入口
   - 如 `QdrantController` 定义 Qdrant 的部署、启用、禁用、删除、重启等流程

2. **Flow (流程)**
   - 定义具体的操作流程
   - 如 `K8sQdrantApplyFlow` 定义 Qdrant 部署的完整流程

3. **Component (组件)**
   - 流程中的最小执行单元
   - 如 `CreateK8sQdrantClusterComponent` 负责调用 API 创建集群

4. **Service (服务)**
   - 组件的具体实现逻辑
   - 负责调用外部服务和处理业务逻辑

#### 3.2.4 components (外部服务调用组件)

封装对所有外部服务的调用：

```
components/
├── base.py                  # API 调用基类
├── kubernetes/              # K8s 相关 API
│   └── client.py           # Kubernetes API 客户端
├── cc/                      # CMDB API
├── job/                     # JOB API
├── itsm/                    # ITSM API
├── bkmonitorv3/            # 监控 API
├── dns/                     # DNS API
└── ...                      # 其他外部服务
```

**KubernetesApi 客户端核心方法：**

```python
# 集群管理
create_cluster(params)        # 创建集群
delete_cluster(params)        # 删除集群
cluster_describe(params)      # 获取集群信息

# 集群操作
restart_cluster(params)       # 重启集群
disable_cluster(params)       # 禁用集群
enable_cluster(params)        # 启用集群

# 组件操作
restart_component(params)     # 重启组件
hscaling_component(params)    # 水平扩缩容
vscaling_component(params)    # 垂直扩容
vexpansion_component(params)  # 磁盘扩容

# 网络相关
apply_clb(params)            # 申请 CLB
get_clb(params)               # 获取 CLB 详情
expose_ports(params)          # 暴露端口

# 其他
write_back_cluster_id(params)  # 回写集群 ID
update_log_ticket_id(params)   # 更新日志单据 ID
```

## 4. 请求处理流程

### 4.1 完整的请求生命周期

```
1. 前端发起 HTTP 请求
   ↓
2. Django URL Router (urls.py) 路由匹配
   ↓
3. DRF ViewSet 处理请求
   ↓
4. Serializer 验证请求参数
   ↓
5. 业务逻辑处理
   ├── 直接处理并返回
   └── 创建 Ticket 工单
       ↓
6. Ticket 工单创建流程
   ├── BuilderFactory 创建对应的 Builder
   ├── Builder 初始化工单流程 (init_ticket_flows)
   │   ├── 创建 ITSM 审批节点 (可选)
   │   ├── 创建人工确认节点 (可选)
   │   ├── 创建资源申请节点 (可选)
   │   └── 创建执行节点 (Inner Flow)
   ↓
7. Flow 流程执行
   ├── Controller 定义流程场景
   ├── Flow 构建流程管道
   ├── Component 执行具体任务
   │   ├── Service 调用外部 API
   │   └── 处理返回结果
   ↓
8. 返回结果给前端
```

### 4.2 URL 路由配置

主路由 (`urls.py`) 定义了所有 API 的路径：

```python
api_patterns = [
    path("tickets/", include("backend.ticket.urls")),           # 工单相关
    path("kubernetes/", include("backend.db_services.kubernetes.urls")),  # K8s 数据库
    path("mysql/", include("backend.db_services.mysql.urls")),  # MySQL
    path("redis/", include("backend.db_services.redis.urls")),  # Redis
    # ... 其他数据库类型
    path("v1/flow/", include("backend.flow.urls")),            # 流程相关
    path("conf/", include("backend.configuration.urls")),       # 配置相关
    path("iam/", include("backend.iam_app.urls")),             # 权限相关
    # ...
]
```

## 5. 数据模型关系

### 5.1 核心数据模型

```
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│     Ticket      │       │      Flow       │       │    Cluster      │
│  (工单)         │───────│  (流程)         │───────│  (集群)         │
│                 │  1:N  │                 │  N:1  │                 │
└─────────────────┘       └─────────────────┘       └─────────────────┘
        │                         │                         │
        │                         │                         │
        ▼                         ▼                         ▼
┌─────────────────┐       ┌─────────────────┐       ┌─────────────────┐
│  Ticket.Details │       │  Flow.Details   │       │    Machine      │
│  (工单详情)      │       │  (流程参数)      │       │  (机器)         │
└─────────────────┘       └─────────────────┘       └─────────────────┘
```

### 5.2 Ticket 工单模型

```python
class Ticket(models.Model):
    id                      # 工单 ID
    ticket_type             # 工单类型 (如 K8S_QDRANT_HA_APPLY)
    status                  # 工单状态
    creator                 # 创建人
    bk_biz_id              # 业务 ID
    details                # 工单详情 (JSON)
    # ...
```

### 5.3 Flow 流程模型

```python
class Flow(models.Model):
    id                      # 流程 ID
    ticket                  # 关联工单
    flow_type               # 流程类型 (INNER_FLOW, BK_ITSM, PAUSE, etc.)
    status                  # 流程状态
    details                # 流程参数 (JSON)
    # ...
```

## 6. 技术栈详解

### 6.1 核心框架

| 技术 | 版本 | 用途 |
|------|------|------|
| Django | 3.x+ | Web 框架 |
| Django REST Framework | 3.x+ | REST API 框架 |
| drf-yasg | - | API 文档生成 (Swagger) |
| Django Filters | - | 数据过滤 |

### 6.2 流程引擎

| 技术 | 用途 |
|------|------|
| Pipeline | 蓝鲸 Pipeline 流程引擎 |
| Bamboo | 自定义流程编排框架 |

### 6.3 数据库

| 技术 | 用途 |
|------|------|
| MySQL | 主数据库 |
| Redis | 缓存和 Session |

### 6.4 外部集成

| 服务 | 用途 |
|------|------|
| dbm-service (k8s-dbs) | K8s 数据库服务 API |
| BK CMDB | 蓝鲸配置管理 |
| BK JOB | 蓝鲸作业平台 |
| BK ITSM | 蓝鲸审批系统 |
| BK Monitor | 蓝鲸监控 |
| BK IAM | 蓝鲸权限中心 |

## 7. 配置管理

### 7.1 配置文件结构

```
settings/
├── __init__.py
├── base.py                 # 基础配置
├── dev.py                  # 开发环境配置
├── prod.py                 # 生产环境配置
└── test.py                 # 测试环境配置
```

### 7.2 关键配置项

```python
# 数据库配置
DATABASES = {
    'default': {
        'ENGINE': 'django.db.backends.mysql',
        'NAME': 'dbm',
        'USER': 'xxx',
        'PASSWORD': 'xxx',
        'HOST': 'xxx',
        'PORT': '3306',
    }
}

# 外部服务域名配置 (domains.py)
KUBERNETES_APIGW_DOMAIN = "http://k8s-dbs.service.consul"  # K8s DB 服务地址
BK_CMDB_APIGW_DOMAIN = "http://cmdb.service.consul"          # CMDB 服务地址
# ...
```

## 8. 权限管理

### 8.1 IAM 集成

系统通过 `iam_app` 模块集成蓝鲸权限中心：

```
iam_app/
├── urls.py                 # 权限相关 API
├── views.py                # 权限视图
├── dataclass/              # 权限数据结构
│   └── actions.py         # 权限动作定义
└── handlers/               # 权限处理逻辑
```

### 8.2 权限动作定义

```python
class ActionEnum(Enum):
    # Qdrant 相关权限
    K8S_QDRANT_APPLY = "k8s_qdrant_apply"      # 部署权限
    K8S_QDRANT_DESTROY = "k8s_qdrant_destroy"  # 卸载权限
    K8S_QDRANT_START = "k8s_qdrant_start"      # 启用权限
    K8S_QDRANT_STOP = "k8s_qdrant_stop"        # 禁用权限
    K8S_QDRANT_RESTART = "k8s_qdrant_restart"  # 重启权限
    # ...
```

## 9. 日志和监控

### 9.1 日志配置

系统使用 Python logging 模块，按模块分类日志：

```python
logger = logging.getLogger("root")       # 根日志
logger = logging.getLogger("flow")       # 流程引擎日志
logger = logging.getLogger("iam")        # 权限相关日志
```

### 9.2 监控集成

- 集成蓝鲸监控 (BK Monitor)
- 支持自定义指标上报
- 流程执行状态监控

## 10. 开发指南

### 10.1 新增数据库类型支持

1. 在 `db_services/` 下创建新的子模块
2. 定义数据模型和序列化器
3. 实现 ViewSet 和 API 接口
4. 在 `urls.py` 中注册路由

### 10.2 新增工单类型

1. 在 `ticket/builders/` 下创建新的构建器
2. 定义 Serializer 验证参数
3. 实现 FlowParamBuilder 构建流程参数
4. 实现 TicketFlowBuilder 定义工单流程
5. 使用 `@BuilderFactory.register` 注册工单类型

### 10.3 新增流程场景

1. 在 `flow/engine/controller/` 下定义 Controller
2. 在 `flow/engine/bamboo/scene/` 下实现 Flow
3. 在 `flow/plugins/components/collections/` 下实现 Component
4. 在 Controller 中注册流程方法

## 11. 总结

DBM-UI 后端采用经典的分层架构设计，通过工单系统和流程引擎实现复杂的数据库运维操作管理。核心特点包括：

1. **模块化设计**：按数据库类型和功能模块清晰划分
2. **流程编排**：通过 Pipeline 引擎支持复杂的运维操作编排
3. **工单管理**：统一的工单系统管理所有运维操作
4. **外部集成**：完善的外部服务调用封装
5. **权限控制**：细粒度的权限管理
6. **可扩展性**：基于 Builder 模式和注册机制，易于扩展新功能

该架构能够很好地支持多种数据库类型的管理，并支持复杂的运维操作编排和审批流程。
