# BlueKing DBM - dbm-ui 模块深度分析报告

> 文档生成时间：2026-06-26
> 模块路径：`dbm-ui/`

---

## 目录

- [一、模块概述](#一模块概述)
- [二、整体架构](#二整体架构)
- [三、后端架构分析（Django）](#三后端架构分析django)
- [四、前端架构分析（Vue 3）](#四前端架构分析vue-3)
- [五、核心业务模块详解](#五核心业务模块详解)
- [六、API 接口架构](#六api-接口架构)
- [七、数据库支持矩阵](#七数据库支持矩阵)
- [八、工单与流程引擎](#八工单与流程引擎)
- [九、技术栈详解](#九技术栈详解)
- [十、配置与部署](#十配置与部署)

---

## 一、模块概述

`dbm-ui` 是 BlueKing DBM 的**主应用模块**，采用前后端分离架构：

| 属性 | 说明 |
|------|------|
| **后端技术** | Python + Django + Django REST Framework + Celery |
| **前端技术** | Vue 3 + TypeScript + Vite + Pinia |
| **进程架构** | Django Web + Celery Worker + Celery Beat |
| **数据库** | MySQL（主库）+ MySQL（报表库）+ MySQL（统计库）+ Doris |
| **缓存** | Redis |
| **任务队列** | Celery（Redis/RabbitMQ 作为 Broker） |

### 模块定位

```
┌──────────────────────────────────────────────────────────────────┐
│                        dbm-ui 模块                             │
│  ┌──────────────────┐    ┌──────────────────┐                │
│  │  frontend/       │    │  backend/        │                │
│  │  Vue 3 前端     │◄───┤  Django 后端     │                │
│  │                  │───►│                  │                │
│  │  - 用户界面      │    │  - 业务逻辑      │                │
│  │  - 交互体验      │    │  - API 服务      │                │
│  │  - 状态管理      │    │  - 异步任务      │                │
│  └──────────────────┘    └────────┬─────────┘                │
│                                   │                           │
│                          ┌────────┴─────────┐                 │
│                          │  外部服务调用    │                 │
│                          │  - dbm-services │                 │
│                          │  - 蓝鲸生态     │                 │
│                          └──────────────────┘                 │
└──────────────────────────────────────────────────────────────────┘
```

---

## 二、整体架构

### 2.1 请求流转图

```
┌──────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  Browser │────►│  Nginx   │────►│  Django  │────►│  MySQL  │
│  (用户)  │     │ (反向代理)│     │  (Python) │     │ (元数据库)│
└──────────┘     └──────────┘     └────┬─────┘     └──────────┘
                                       │
                    ┌──────────────────┬┴──────────┬───────────┐
                    ▼                  ▼          ▼           ▼
             ┌──────────┐      ┌──────────┐  ┌──────────┐ ┌──────────┐
             │  Redis   │      │  Celery  │  │  Doris   │ │  Kafka  │
             │  (缓存)  │      │ (异步任务)│  │ (数仓)   │ │ (消息队列)│
             └──────────┘      └──────────┘  └──────────┘ └──────────┘
                    │                  │
                    ▼                  ▼
             ┌──────────┐      ┌──────────┐
             │  Grafana │      │ Go 微服务 │
             │ (监控展示)│      │(dbm-services)│
             └──────────┘      └──────────┘
```

### 2.2 进程模型

| 进程 | 说明 | 启动命令 |
|------|------|----------|
| **Django Web** | 提供 REST API 和前端页面 | `python manage.py runserver` |
| **Celery Worker** | 执行异步任务 | `celery -A backend worker -l info` |
| **Celery Beat** | 定时任务调度器 | `celery -A backend beat -l info` |
| **Vite Dev Server** | 前端开发服务器（开发环境） | `npm run dev` |

---

## 三、后端架构分析（Django）

### 3.1 目录结构

```
dbm-ui/backend/
├── backend/                    # Django 项目主目录
│   ├── urls.py                 # 主路由配置
│   ├── settings.py             # 设置（继承自 config/）
│   ├── wsgi.py                # WSGI 入口
│   ├── env.py                 # 环境变量管理
│   ├── bk_web/                # Web 通用组件
│   ├── core/                  # 核心工具模块
│   ├── components/            # 第三方系统集成
│   └── homepage/              # 首页视图
│
├── [业务模块]/                # 各业务 APP
│   ├── db_meta/               # 元数据管理
│   ├── db_monitor/            # 监控告警
│   ├── configuration/         # 配置管理
│   ├── ticket/                # 工单系统
│   ├── flow/                  # 流程引擎
│   ├── db_event/              # 事件管理
│   ├── db_report/             # 报表统计
│   ├── db_package/            # 包管理
│   ├── db_proxy/              # 代理层
│   ├── db_dirty/              # 数据清洗
│   ├── db_periodic_task/      # 定时任务
│   ├── db_services/           # 数据库服务
│   ├── iam_app/              # 权限管理
│   └── dbm_aiagent/          # AI 助手（可选）
│
├── config/                     # 配置文件
│   └── default.py             # 主配置文件
│
├── manage.py                   # Django 管理命令
├── pyproject.toml              # Python 依赖管理（Poetry）
└── pytest.ini                  # 测试配置
```

### 3.2 核心 APP 详解

#### 3.2.1 db_meta - 元数据管理

`db_meta` 是系统的**数据核心**，负责维护所有数据库资源的元数据。

**职责：**
- 维护 DB 集群、实例、机器等数据及关系
- 为 `db_service` 提供集群拓扑关系等查询
- 为 `flow` 流程提供元数据增删改方法
- 为 `dbha`、`dbpriv` 等服务提供接口

**目录结构：**
```
db_meta/
├── api/                    # 元数据实际操作方法（唯一允许写入 Model 的层）
│   ├── cluster/            # 集群操作
│   │   ├── base/          # 抽象基类
│   │   │   ├── handler.py # ClusterHandler 基类
│   │   │   └── graph.py  # 拓扑图生成
│   │   ├── tendbha/       # TenDBHA 集群处理器
│   │   ├── tendiscache/   # TendisCache 集群处理器
│   │   └── ...            # 其他集群类型
│   ├── machine.py          # 机器操作
│   ├── storage_instance.py # 存储实例操作
│   └── proxy_instance.py   # 代理实例操作
├── models/                 # 数据模型定义
├── views/                  # 服务接口（供其他服务调用）
├── flatten/                # 关联查询/字段补充
├── enums/                  # 枚举类型定义
└── validators/             # 自定义校验器
```

**ClusterHandler 设计模式：**
```python
# 所有集群类型必须继承 ClusterHandler 并实现以下方法
class ClusterHandler(ABC):
    cluster_type = None  # 必须指定集群类型
    
    @classmethod
    def create(cls, *args, **kwargs):
        """创建集群 - 必须实现"""
        raise NotImplementedError
    
    def decommission(self):
        """下架集群 - 必须实现"""
        raise NotImplementedError
    
    def topo_graph(self):
        """提供集群关系拓扑图 - 必须实现"""
        raise NotImplementedError
```

#### 3.2.2 ticket - 工单系统

工单系统是数据库变更操作的**流程入口**，所有变更操作都需要通过工单进行审批和执行。

**关键目录：**
```
ticket/
├── builders/               # 工单流程构建器（核心）
│   ├── __init__.py        # 导出所有构建器
│   ├── mysql/             # MySQL 相关工单
│   ├── redis/             # Redis 相关工单
│   ├── mongodb/           # MongoDB 相关工单
│   ├── bigdata/           # 大数据相关工单
│   ├── common/            # 通用构建器
│   └── ...                # 其他数据库类型
├── flows/                 # 工单流程定义
├── serializers.py          # 序列化器
├── views.py               # 视图
└── urls.py                # 路由
```

#### 3.2.3 flow - 流程引擎

基于蓝鲸 Pipeline 框架封装的**工作流引擎**，负责编排复杂的数据库操作任务。

**核心概念：**
- **Pipeline**：流水线，由多个 Activity 组成
- **Activity**：活动节点，执行具体任务
- **Gateway**：网关，控制流程分支
- **Data**：数据上下文，在节点间传递

#### 3.2.4 db_services - 数据库服务层

按数据库类型组织的**业务服务层**，为每个数据库类型提供完整的生命周期管理。

**支持的数据库服务：**
```
db_services/
├── mysql/                 # MySQL 服务
│   ├── cluster/           # 集群管理
│   ├── instance/          # 实例管理
│   ├── permission/        # 权限管理
│   ├── toolbox/           # 工具箱
│   ├── sql_import/        # SQL 导入
│   └── ...
├── redis/                 # Redis 服务
├── mongodb/              # MongoDB 服务
├── sqlserver/            # SQL Server 服务
├── oracle/               # Oracle 服务
├── bigdata/              # 大数据服务
│   ├── doris/            # Doris
│   ├── es/               # Elasticsearch
│   ├── hdfs/             # HDFS
│   ├── kafka/            # Kafka
│   ├── pulsar/           # Pulsar
│   └── influxdb/         # InfluxDB
├── kubernetes/           # K8s 数据库
├── dbconfig/             # 配置管理
├── dbresource/           # 资源管理
└── ...
```

### 3.3 中间件架构

```python
# config/default.py 中定义的中间件链
MIDDLEWARE = (
    "corsheaders.middleware.CorsMiddleware",           # 跨域处理
    "pyinstrument.middleware.ProfilerMiddleware",      # 性能分析
    "backend.bk_web.middleware.ExternalProxyMiddleware", # 外部代理
    "apigw_manager.apigw.authentication.*",            # API 网关认证
    "blueapps.middleware.request_provider.*",          # 请求上下文
    "django.middleware.*",                             # Django 内置
    "backend.bk_web.middleware.DBMLoginRequiredMiddleware", # DBM 登录
    "blueapps.core.exceptions.middleware.*",           # 异常处理
    "django.middleware.locale.*",                     # 国际化
)
```

### 3.4 数据库路由

系统使用**多数据库**架构，通过 Router 控制数据分布：

```python
# config/default.py
DATABASES = {
    "default": {...},      # 主库（元数据、业务数据）
    "report_db": {...},    # 报表库（容量、性能报表）
    "stats_db": {...},     # 统计库（统计数据）
    "doris": {...},        # Doris 数仓（大数据分析）
}

DATABASE_ROUTERS = [
    "backend.db_report.database_router.ReportRouter",  # 报表路由
    "backend.db_report.database_router.StatsRouter",   # 统计路由
    "backend.db_report.database_router.SkipMigrateRouter", # 跳过迁移
]
```

---

## 四、前端架构分析（Vue 3）

### 4.1 技术栈

| 类别 | 技术 | 版本 | 用途 |
|------|------|------|------|
| **构建工具** | Vite | 8.0+ | 快速构建和热更新 |
| **框架** | Vue | 3.5+ | UI 框架 |
| **语言** | TypeScript | 6.0+ | 类型安全 |
| **状态管理** | Pinia | 3.0+ | 响应式状态管理 |
| **路由** | Vue Router | 5.1+ | 页面路由 |
| **UI 组件** | bkui-vue + Element Plus | - | 蓝鲸风格组件 |
| **HTTP** | Axios | 1.18+ | API 请求 |
| **图表** | ECharts | 6.1+ | 数据可视化 |
| **编辑器** | Monaco Editor | 0.55+ | SQL 编辑器 |
| **流程图** | @antv/g6 | 5.1+ | 拓扑图、流程图 |

### 4.2 目录结构

```
dbm-ui/frontend/src/
├── App.vue                     # 根组件
├── main.ts                     # 入口文件
│
├── views/                      # 页面视图（业务页面）
│   ├── ticket-center/          # 工单中心
│   ├── db-manage/              # 数据库管理
│   │   ├── mysql/             # MySQL 管理
│   │   ├── redis/             # Redis 管理
│   │   ├── mongodb/           # MongoDB 管理
│   │   └── ...
│   ├── monitor-alarm/         # 监控告警
│   ├── db-configure/          # 配置管理
│   ├── resource-manage/       # 资源管理
│   ├── audit-entries/         # 审计日志
│   └── ...
│
├── components/                 # 通用组件（80+ 个）
│   ├── db-editor/             # SQL 编辑器
│   ├── db-table/              # 增强表格
│   ├── db-log/                # 日志展示
│   ├── cluster-selector/      # 集群选择器
│   ├── instance-selector/     # 实例选择器
│   ├── ticket-detail/         # 工单详情
│   └── ...
│
├── services/                   # API 服务层
│   ├── source/                # API 请求源
│   ├── model/                 # 数据模型
│   └── http.ts                # HTTP 配置
│
├── stores/                     # Pinia 状态管理
│   ├── modules/               # 状态模块
│   └── index.ts               # Store 入口
│
├── router/                     # 路由配置
│   ├── modules/               # 路由模块
│   └── index.ts               # 路由入口
│
├── hooks/                      # 组合式函数（Composition API）
│   ├── useCreateTicket.tsx    # 创建工单
│   ├── useTicketDetail.ts     # 工单详情
│   ├── useTableSettings.ts    # 表格设置
│   └── ...
│
├── types/                      # TypeScript 类型定义
├── utils/                      # 工具函数
├── styles/                     # 全局样式
└── locales/                    # 国际化资源
```

### 4.3 组件体系

前端拥有 **80+ 个自定义组件**，形成了完整的数据库管理组件库：

#### 核心业务组件

| 组件 | 功能 | 使用场景 |
|------|------|----------|
| `db-editor` | SQL 编辑器 | SQL 执行、审核 |
| `db-table` | 增强表格 | 数据展示（支持排序、筛选、导出） |
| `db-log` | 日志查看器 | 任务日志、操作日志 |
| `cluster-selector` | 集群选择器 | 集群选择（支持多选、搜索） |
| `instance-selector` | 实例选择器 | 实例选择 |
| `ticket-detail` | 工单详情 | 工单查看和审批 |
| `mysql-toolbox` | MySQL 工具箱 | 快速执行 MySQL 命令 |

#### 通用 UI 组件

| 组件 | 功能 |
|------|------|
| `db-search-select` | 搜索选择器 |
| `db-sideslider` | 侧滑面板 |
| `db-form` | 表单组件 |
| `db-upload` | 文件上传 |
| `render-table` | 渲染表格 |
| `ticket-status-tag` | 工单状态标签 |

### 4.4 状态管理（Pinia）

```typescript
// stores/modules/ 下的状态模块
├── business.ts          // 业务信息
├── cluster.ts           // 集群状态
├── ticket.ts            // 工单状态
├── user.ts              // 用户信息
├── permission.ts        // 权限状态
└── ...
```

### 4.5 Hooks 设计

项目大量使用 **Composition API Hooks** 进行逻辑复用：

```typescript
// 常用 Hooks
├── useCreateTicket.tsx     // 创建工单
├── useTicketDetail.ts      // 获取工单详情
├── useTableSettings.ts     // 表格设置持久化
├── useStretchLayout.ts     // 表格高度自适应
├── useCopy.ts              // 复制功能
├── useDebouncedRef.ts      // 防抖 Ref
└── ...
```

---

## 五、核心业务模块详解

### 5.1 工单中心（Ticket Center）

工单中心是用户操作的**核心入口**，所有数据库变更都通过工单进行。

**工单类型（部分）：**

| 数据库 | 工单类型 |
|--------|----------|
| MySQL | 部署集群、扩容、缩容、主从切换、授权、备份、导入 SQL、定点回滚... |
| Redis | 部署集群、扩容、缩容、故障修复、DTS 迁移、热点 Key 分析... |
| MongoDB | 部署集群、扩容、缩容、添加分片、备份恢复、数据导出... |
| BigData | 部署 ES/Kafka/Doris、扩容、缩容、替换节点... |

**工单状态流转：**
```
创建 → 待审批 → 已批准 → 执行中 → 执行成功
                  ↓
               已拒绝 → 已关闭
                  ↓
         (执行中) 失败 → 已终止
```

### 5.2 数据库管理（DB Manage）

按数据库类型组织的管理页面：

```
db-manage/
├── mysql/               # MySQL 管理
│   ├── cluster-list/    # 集群列表
│   ├── instance-list/   # 实例列表
│   ├── backup-list/     # 备份列表
│   ├── privilege/       # 权限管理
│   └── ...
├── redis/               # Redis 管理
├── mongodb/             # MongoDB 管理
├── sqlserver/           # SQL Server 管理
├── oracle/              # Oracle 管理
├── doris/               # Doris 管理
├── kafka/               # Kafka 管理
└── ...
```

### 5.3 监控告警（Monitor Alarm）

集成蓝鲸监控和 Grafana 的**监控告警系统**：

- **监控指标**：容量、性能、可用性
- **告警策略**：阈值告警、同比告警、智能告警
- **告警通知**：邮件、短信、企业微信
- **可视化**：Grafana 仪表盘嵌入

### 5.4 配置管理（DB Configure）

管理数据库**个性化配置和版本**：

- **配置模板**：预定义的数据库配置模板
- **版本管理**：数据库版本升级和回滚
- **参数对比**：实例间参数差异对比
- **批量修改**：批量修改实例参数

### 5.5 资源管理（Resource Manage）

管理数据库所需的**基础设施资源**：

- **主机管理**：数据库主机的生命周期管理
- **资源池**：资源申请和分配
- **规格管理**：主机规格定义
- **资源预览**：资源使用情况可视化

---

## 六、API 接口架构

### 6.1 REST API 路由结构

根据 `urls.py` 分析，API 路由按业务模块组织：

```
/apis/
├── tickets/             # 工单管理
├── mysql/               # MySQL 服务
├── redis/               # Redis 服务
├── mongodb/             # MongoDB 服务
├── sqlserver/           # SQL Server 服务
├── oracle/              # Oracle 服务
├── bigdata/             # 大数据服务
├── kubernetes/          # K8s 数据库
├── configs/             # 配置管理
├── cluster_entry/       # 集群入口
├── dbresource/          # 资源管理
├── partition/           # 分区管理
├── packages/            # 包管理
├── version/             # 版本管理
├── conf/                # 配置
├── monitor/             # 监控
├── event/               # 事件
├── core/                # 核心服务
├── iam/                 # 权限
├── proxypass/           # 代理
├── dbextension/         # DB 扩展
├── db_dirty/            # 数据清洗
├── dbbase/              # 基础服务
├── quick_search/        # 快速搜索
├── tag/                 # 标签
├── plugin/              # 插件
├── legacy/              # 遗留接口
├── ipchooser/           # IP 选择器
├── infras/              # 基础设施
├── taskflow/            # 任务流
├── risk_memo/           # 风险备注
├── cmdb/                # CMDB 集成
├── users/               # 用户管理
├── group/               # 用户组
└── ai/                  # AI 助手（可选）
```

### 6.2 DRF 配置

```python
# REST Framework 配置
REST_FRAMEWORK = {
    "DEFAULT_AUTHENTICATION_CLASSES": [
        "rest_framework.authentication.SessionAuthentication",
    ],
    "DEFAULT_PERMISSION_CLASSES": [
        "backend.iam_app.handlers.drf_perm.base.IsAuthenticatedPermission",
    ],
    "DEFAULT_FILTER_BACKENDS": [
        "django_filters.rest_framework.DjangoFilterBackend",
    ],
    "DEFAULT_RENDERER_CLASSES": [
        "backend.bk_web.renderers.BKAPIRenderer",
        "rest_framework.renderers.BrowsableAPIRenderer",
    ],
    "DEFAULT_PAGINATION_CLASS": "rest_framework.pagination.LimitOffsetPagination",
    "EXCEPTION_HANDLER": "backend.bk_web.handlers.drf_exception_handler",
}
```

---

## 七、数据库支持矩阵

### 7.1 支持的数据库类型

| 数据库类型 | 集群模式 | 支持的操作 |
|-----------|---------|-----------|
| **MySQL** | TenDBHA、TenDBSingle | 部署、扩容、缩容、主从切换、备份恢复、导入SQL、授权、定点回滚、数据校验 |
| **Redis** | Redis Cluster、Sentinel、Twemproxy | 部署、扩容、缩容、故障修复、DTS迁移、热点Key分析、大Key分析 |
| **MongoDB** | Replica Set、Sharded Cluster | 部署、扩容、缩容、添加分片、备份恢复、数据导出、版本升级 |
| **SQL Server** | 单机、主从 | 部署、备份恢复、日志恢复 |
| **Oracle** | 单机、RAC | 部署、SQL执行 |
| **Doris** | - | 部署、扩容、缩容、替换节点、升级 |
| **Elasticsearch** | - | 部署、扩容、缩容、替换节点 |
| **Kafka** | - | 部署、扩容、缩容、分区重平衡 |
| **HDFS** | - | 部署、扩容、缩容、替换节点 |
| **InfluxDB** | - | 部署、扩容、缩容、替换节点 |
| **Pulsar** | - | 部署、扩容、缩容 |
| **Riak** | - | 部署、管理 |

### 7.2 大数据组件支持

```
bigdata/
├── doris/          # 分析型数据库
├── es/             # 搜索引擎
├── hdfs/           # 分布式存储
├── kafka/          # 消息队列
├── pulsar/         # 消息队列
├── influxdb/       # 时序数据库
└── vm/             # VictoriaMetrics
```

---

## 八、工单与流程引擎

### 8.1 工单流程构建器（Builders）

`ticket/builders/` 是工单系统的**核心引擎**，每个数据库操作都对应一个 Builder。

**Builder 组织结构：**
```
builders/
├── common/             # 通用构建器
│   ├── base.py         # 基础类
│   ├── bigdata.py      # 大数据通用
│   └── ...
├── mysql/              # MySQL 构建器
│   ├── mysql_ha_apply.py      # 部署 HA 集群
│   ├── mysql_single_apply.py  # 部署单机
│   ├── mysql_add_slave.py     # 添加从库
│   ├── mysql_master_fail_over.py # 主库故障切换
│   ├── mysql_import_sqlfile.py    # 导入 SQL
│   ├── mysql_fixpoint_rollback.py # 定点回滚
│   └── ...
├── redis/              # Redis 构建器
├── mongodb/            # MongoDB 构建器
├── doris/              # Doris 构建器
├── es/                 # ES 构建器
├── kafka/              # Kafka 构建器
└── ...
```

### 8.2 流程引擎架构

基于**蓝鲸 Pipeline** 框架：

```python
# 一个典型的工单流程
Pipeline → StartNode → Activity1 → Activity2 → ... → EndNode
                       ↓
                    Gateway (分支/汇聚)
```

**Activity 类型：**
- `ServiceActivity`：执行具体服务
- `SubProcess`：子流程
- `EmptyStartEvent` / `EmptyEndEvent`：开始/结束事件

---

## 九、技术栈详解

### 9.1 后端技术栈

| 类别 | 技术 | 用途 |
|------|------|------|
| **Web 框架** | Django 3.2+ | Web 应用框架 |
| **REST 框架** | DRF | RESTful API |
| **认证** | 蓝鲸认证 + JWT | 用户认证 |
| **权限** | 蓝鲸 IAM | 权限管理 |
| **任务队列** | Celery + Redis | 异步任务 |
| **数据库** | MySQL + Django ORM | 数据持久化 |
| **连接池** | dj_db_conn_pool | 数据库连接池 |
| **缓存** | django-redis | Redis 缓存 |
| **加密** | bkcrypto | 数据加密 |
| **API 文档** | drf-yasg | Swagger 文档 |
| **监控** | OpenTelemetry | APM 监控 |

### 9.2 前端技术栈

| 类别 | 技术 | 版本 |
|------|------|------|
| **包管理** | npm | - |
| **构建** | Vite | 8.0+ |
| **框架** | Vue | 3.5+ |
| **语言** | TypeScript | 6.0+ |
| **状态** | Pinia | 3.0+ |
| **路由** | Vue Router | 5.1+ |
| **UI** | bkui-vue + Element Plus | - |
| **HTTP** | Axios | 1.18+ |
| **图表** | ECharts + G6 | - |
| **编辑器** | Monaco | 0.55+ |
| **国际化** | vue-i18n | 11.4+ |
| **Lint** | ESLint + Oxlint | - |

### 9.3 开发工具链

```json
// package.json 中的开发工具
{
    "lint:oxlint": "oxlint . --fix",           // Rust 编写的快速 Linter
    "lint:lint-staged": "lint-staged",         // 提交前检查
    "type-check": "vue-tsc --build",           // 类型检查
    "e2e": "cypress run",                     // E2E 测试
    "test": "start-server-and-test"            // 测试启动
}
```

---

## 十、配置与部署

### 10.1 环境变量管理

```python
# backend/env.py - 环境变量管理类
class Env:
    # 应用配置
    APP_CODE = os.getenv("APP_CODE")
    SECRET_KEY = os.getenv("SECRET_KEY")
    
    # 数据库配置
    DB_HOST = os.getenv("DB_HOST")
    DB_PORT = os.getenv("DB_PORT")
    DB_NAME = os.getenv("DB_NAME")
    DB_USER = os.getenv("DB_USER")
    DB_PASSWORD = os.getenv("DB_PASSWORD")
    
    # Redis 配置
    REDIS_URL = os.getenv("REDIS_URL")
    
    # 蓝鲸配置
    BK_COMPONENT_API_URL = os.getenv("BK_COMPONENT_API_URL")
    BK_IAM_SYSTEM_ID = os.getenv("BK_IAM_SYSTEM_ID")
    
    # 功能开关
    ENABLE_DBM_AI = os.getenv("ENABLE_DBM_AI", False)
    ENABLE_OTEL_TRACE = os.getenv("ENABLE_OTEL_TRACE", False)
```

### 10.2 部署架构

```
┌─────────────────────────────────────────────────┐
│              Kubernetes Pod                   │
│  ┌─────────────┐  ┌─────────────┐           │
│  │  Django     │  │  Celery    │           │
│  │  Web        │  │  Worker    │           │
│  └─────────────┘  └─────────────┘           │
│  ┌─────────────┐  ┌─────────────┐           │
│  │  Celery    │  │  Vite      │           │
│  │  Beat      │  │  (Dev only)│           │
│  └─────────────┘  └─────────────┘           │
└─────────────────────────────────────────────────┘
```

### 10.3 Dockerfile 构建

```dockerfile
# 多阶段构建
FROM python:3.11 AS backend-builder
# 安装 Python 依赖

FROM node:22 AS frontend-builder
# 构建前端静态文件

FROM python:3.11 AS production
# 生产镜像
COPY --from=backend-builder /app
COPY --from=frontend-builder /app/static
```

---

## 十一、总结

### 11.1 架构特点

1. **前后端分离**：Vue 3 + Django REST Framework
2. **微服务就绪**：可对接 Go 微服务集群
3. **多数据库支持**：支持 10+ 种数据库类型
4. **流程驱动**：基于 Pipeline 的工单流程引擎
5. **权限完善**：集成蓝鲸 IAM 权限体系
6. **监控完备**：集成 Grafana 和蓝鲸监控

### 11.2 扩展点

| 扩展点 | 说明 |
|--------|------|
| **新增数据库类型** | 在 `db_services/` 下新建模块，实现对应 Handler |
| **新增工单类型** | 在 `ticket/builders/` 下新建 Builder |
| **新增前端页面** | 在 `views/` 下新建页面，在 `router/` 下配置路由 |
| **新增 API** | 在对应 APP 的 `views.py` 和 `urls.py` 中添加 |

---

## 附录

### A. 相关文件位置

| 文件 | 路径 |
|------|------|
| 后端配置 | `dbm-ui/config/default.py` |
| 后端路由 | `dbm-ui/backend/urls.py` |
| 前端配置 | `dbm-ui/frontend/package.json` |
| 前端入口 | `dbm-ui/frontend/src/main.ts` |
| 工单构建器 | `dbm-ui/backend/ticket/builders/` |
| 元数据 API | `dbm-ui/backend/db_meta/api/` |

### B. 下一步分析建议

- [ ] 深入分分析 `flow` 流程引擎的实现细节
- [ ] 分析 `db_meta` 的数据模型设计
- [ ] 分析前端状态管理的具体实现
- [ ] 分析权限系统（IAM）的集成方式
