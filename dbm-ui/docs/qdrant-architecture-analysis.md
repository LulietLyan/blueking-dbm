# Qdrant 模块架构分析文档

> 本文档整理自实际开发过程中的问题讨论，从视图层到流程编排，逐步深入理解 Qdrant 模块的架构设计。

---

## 目录

1. [Qdrant 视图层分析](#1-qdrant-视图层分析)
2. [URL 路由逻辑解析](#2-url-路由逻辑解析)
3. [Controller 到 Component 的调用链路](#3-controller-到-component-的调用链路)
4. [参数传递机制详解](#4-参数传递机制详解)
5. [扩缩容功能现状分析](#5-扩缩容功能现状分析)
6. [架构设计总结](#6-架构设计总结)

---

## 1. Qdrant 视图层分析

### 问题提出

> **问题**：看起来这里定义的数据库服务都只有查看操作？

### 分析结论

**是的，你的观察完全正确！** Qdrant 模块目前确实只实现了查看/查询功能。

#### 当前 `QdrantHaResourceViewSet` 提供的操作

从 [`views.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/db_services/kubernetes/qdrant/views.py) 和父类的定义来看，所有操作都是 **只读（GET）** 的：

| 操作名称 | HTTP 方法 | 说明 |
|---------|----------|------|
| `list` | GET | 获取集群列表 |
| `retrieve` | GET | 获取集群详情 |
| `list_instances` | GET | 获取实例列表 |
| `retrieve_instance` | GET | 获取实例详情 |
| `get_table_fields` | GET | 获取查询返回字段 |
| `get_topo_graph` | GET | 获取集群拓扑 |
| `get_operation_log` | GET | 获取集群操作记录（Kubernetes 父类） |
| `get_component_spec` | GET | 获取集群组件规格（Kubernetes 父类） |
| `list_cluster_entries` | GET | 查询域名列表（ResourceViewSet 父类） |
| `list_machines` | GET | 查询机器列表（ResourceViewSet 父类） |
| `export_cluster` | GET/POST | 导出集群数据（只读导出） |
| `export_instance` | GET/POST | 导出实例数据（只读导出） |

#### 为什么只有查看操作？

从代码设计来看，这个模块的定位是 **资源查询和展示**：

1. **`query.py`** 中的 `QdrantHaListRetrieveResource` 类只继承了查询功能
2. **权限配置** 中虽然定义了多种操作权限（如 `K8S_QDRANT_EDIT`、`K8S_QDRANT_APPLY`、`K8S_QDRANT_DESTROY` 等），但这些只是**权限字段定义**，用于在前端展示按钮权限，实际的**写操作接口并没有实现**
3. **父类 `ResourceViewSet`** 也只提供了查询和导出功能

#### 如果需要添加写操作

如果需要为 Qdrant 添加管理操作，可能需要：

1. **创建新的 ViewSet 动作**，例如：
   ```python
   @action(methods=["POST"], detail=False, url_path="create_cluster")
   def create_cluster(self, request, bk_biz_id: int):
       """创建集群"""
       pass
   
   @action(methods=["POST"], detail=True, url_path="destroy_cluster")
   def destroy_cluster(self, request, bk_biz_id: int, cluster_id: int):
       """删除集群"""
       pass
   ```

2. **参考其他数据库类型的实现**，比如 MySQL 或 Redis，看看它们是如何实现管理操作的

3. **实现对应的业务逻辑**，通常在 `backend/db_services/kubernetes/qdrant/` 下创建新的模块

### 总结

Qdrant 模块目前确实只实现了查看/查询功能，可能的原因：
- 这是一个较新的功能模块，还在逐步完善中
- 写操作可能通过其他流程（如工单、任务流）来实现，而不是直接通过 API
- 需要后续开发补充完整的 CRUD 功能

---

## 2. URL 路由逻辑解析

### 问题提出

> **问题**：关于这个 Qdrant 的视图层和 URL 的路由逻辑我没看懂

### URL 路由层级结构

整个路由是**三层嵌套**的结构：

```
总路由 (假设在根 urls.py)
  ↓
kubernetes/urls.py
  ↓
qdrant/urls.py
  ↓
ViewSet (通过 DRF Router 自动生成)
```

#### 第一层：kubernetes/urls.py

```python
# /Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/db_services/kubernetes/urls.py

urlpatterns = [
    # 其他路径...
    path("bizs/<int:bk_biz_id>/qdrantha/", include("backend.db_services.kubernetes.qdrant.urls")),
    # 其他路径...
]
```

**作用**：将 `bizs/<int:bk_biz_id>/qdrantha/` 开头的请求转发给 Qdrant 的 URL 配置。

#### 第二层：qdrant/urls.py

```python
# /Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/db_services/kubernetes/qdrant/urls.py

from rest_framework.routers import DefaultRouter
from backend.db_services.kubernetes.qdrant.views import QdrantHaResourceViewSet

router = DefaultRouter(trailing_slash=True)
router.register(r"qdrantha_resources", QdrantHaResourceViewSet, basename="qdrantha_resources")

urlpatterns = router.urls
```

**关键点**：
- 使用 DRF 的 `DefaultRouter` 自动生成 RESTful API 路由
- `router.register()` 注册了 ViewSet，会自动生成标准 RESTful 路由
- `basename="qdrantha_resources"` 用于反向解析 URL

#### 第三层：DRF Router 自动生成的 URL

`DefaultRouter` 会为 `QdrantHaResourceViewSet` 自动生成以下 URL 模式：

| HTTP 方法 | URL 路径 | ViewSet 方法 | 说明 |
|----------|---------|-------------|------|
| GET | `/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/` | `list()` | 获取集群列表 |
| POST | `/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/` | `create()` | 创建集群（未实现） |
| GET | `/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/{cluster_id}/` | `retrieve()` | 获取集群详情 |
| PUT | `/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/{cluster_id}/` | `update()` | 更新集群（未实现） |
| PATCH | `/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/{cluster_id}/` | `partial_update()` | 部分更新（未实现） |
| DELETE | `/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/{cluster_id}/` | `destroy()` | 删除集群（未实现） |

### 完整 URL 示例

基于以上配置，实际的 API 端点为：

```
GET  /api/db_services/bizs/123/qdrantha/qdrantha_resources/
     → 获取业务 ID=123 的 Qdrant 集群列表

GET  /api/db_services/bizs/123/qdrantha/qdrantha_resources/456/
     → 获取业务 ID=123 中集群 ID=456 的详情

GET  /api/db_services/bizs/123/qdrantha/qdrantha_resources/456/get_topo_graph/
     → 获取集群 ID=456 的拓扑图（@action 定义的自定义动作）
```

### ViewSet 的继承体系

```
QdrantHaResourceViewSet (qdrant/views.py)
  ↓ 继承
KubernetesResourceViewSet (kubernetes/resources/views.py)
  ↓ 继承
ResourceViewSet (dbbase/resources/viewsets.py)
  ↓ 继承
SystemViewSet (bk_web/viewsets.py)
  ↓ 继承
viewsets.ViewSet (DRF)
```

#### 各层职责

**QdrantHaResourceViewSet**（最底层，Qdrant 特有）：
- 定义 Swagger 文档装饰器（`@method_decorator`）
- 设置 `query_class = QdrantHaListRetrieveResource`
- 配置权限动作列表（`list_perm_actions`）

**KubernetesResourceViewSet**（中间层，K8s 通用）：
- 添加 K8s 特有的方法：`get_operation_log()`、`get_component_spec()`
- 重写 `retrieve_instance()` 方法

**ResourceViewSet**（基类，所有数据库通用）：
- 实现核心的 `list()`、`retrieve()` 方法
- 定义多个 `@action` 方法：`list_instances()`、`get_table_fields()`、`get_topo_graph()` 等
- 处理分页、权限注入等通用逻辑

### 关键装饰器解析

在 `views.py` 中看到的 `@method_decorator` 是用来**为 Swagger 文档添加元数据**的：

```python
@method_decorator(
    name="list",  # 指定要装饰的方法名
    decorator=common_swagger_auto_schema(
        operation_summary=_("获取集群列表"),
        query_serializer=serializers.ListResourceSLZ(),
        responses={status.HTTP_200_OK: yasg_slz.PaginatedResourceSLZ()},
        tags=[constants.RESOURCE_TAG],
    ),
)
class QdrantHaResourceViewSet(KubernetesResourceViewSet):
    ...
```

**作用**：
- 为 `list()` 方法生成 Swagger API 文档
- `operation_summary`：接口描述
- `query_serializer`：查询参数序列化器
- `responses`：响应数据结构
- `tags`：API 分组标签

### 自定义动作（@action）的路由

在 `ResourceViewSet` 中定义的 `@action` 会生成额外的路由：

```python
@action(methods=["GET"], detail=False, url_path="list_instances")
def list_instances(self, request, bk_biz_id: int):
    ...
```

**路由规则**：
- `detail=False`：`/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/list_instances/`
- `detail=True`：`/bizs/{bk_biz_id}/qdrantha/qdrantha_resources/{cluster_id}/get_topo_graph/`

### 完整流程图

```mermaid
graph TD
    A[客户端请求: GET /api/db_services/bizs/123/qdrantha/qdrantha_resources/] --> B[Django URL 路由]
    B --> C{匹配 kubernetes/urls.py}
    C --> D[路径: bizs/123/qdrantha/]
    D --> E[转发到 qdrant/urls.py]
    E --> F{DRF Router 匹配}
    F --> G[调用 QdrantHaResourceViewSet.list()]
    G --> H[继承链: QdrantHaResourceViewSet → KubernetesResourceViewSet → ResourceViewSet]
    H --> I[执行 ResourceViewSet.list() 方法]
    I --> J[调用 query_class.list_clusters()]
    J --> K[QdrantHaListRetrieveResource.list_clusters()]
    K --> L[返回数据]
```

### 为什么只有查看操作？

从代码可以看到：
1. **Router 生成了完整的 RESTful 路由**（包括 POST、PUT、DELETE）
2. **但 ViewSet 没有实现 `create()`、`update()`、`destroy()` 等方法**
3. 如果调用这些未实现的方法，会返回 **405 Method Not Allowed**

---

## 3. Controller 到 Component 的调用链路

### 问题提出

> **问题**：这里 Qdrant 的 controller 是怎么最后调用到 component 中的 DisableK8sQdrantService？

### 完整调用链路图

```mermaid
graph TD
    A[QdrantController.qdrant_disable_scene] -->|创建 Flow| B[K8sQdrantDisableFlow]
    B -->|调用| C[deploy_qdrant_flow]
    C -->|创建 Builder| D[Builder]
    D -->|add_act| E[ServiceActivity]
    E -->|component_code| F[DisableK8sQdrantComponent]
    F -->|bound_service| G[DisableK8sQdrantService]
    C -->|run_pipeline| H[Bamboo Engine]
    H -->|执行 Pipeline| E
    H -->|根据 component_code 查找| F
    H -->|调用| G._execute
```

### 详细步骤解析

#### 1️⃣ Controller 层 - 入口

**文件**: [`qdrant.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/flow/engine/controller/qdrant.py)

```python
class QdrantController(BaseController):
    def qdrant_disable_scene(self):
        """Qdrant禁用流程"""
        # 1. 创建 Flow 实例
        flow = K8sQdrantDisableFlow(root_id=self.root_id, data=self.ticket_data)
        # 2. 调用 Flow 的部署方法
        flow.deploy_qdrant_flow()
```

**作用**：
- Controller 是入口层，负责接收单据请求
- 创建对应的 Flow 对象，并传入 `root_id` 和 `ticket_data`

#### 2️⃣ Flow 层 - 编排流程

**文件**: `qdrant_disable_flow.py`

```python
class K8sQdrantDisableFlow(K8sQdrantBaseFlow):
    def deploy_qdrant_flow(self):
        """禁用qdrant集群"""
        # 1. 创建 Builder 实例
        qdrant_pipeline = Builder(root_id=self.root_id, data=self.data)
        
        # 2. 准备参数
        act_kwargs = K8sQdrantActKwargs(bk_cloud_id=self.bk_cloud_id)
        act_kwargs.set_trans_data_dataclass = K8sQdrantApplyContext.__name__
        
        # 3. 添加活动节点（关键！）
        qdrant_pipeline.add_act(
            act_name=_("禁用Qdrant集群"), 
            act_component_code=DisableK8sQdrantComponent.code,  # ← 这里传入 Component 的 code
            kwargs=asdict(act_kwargs)
        )
        
        # 4. 运行 Pipeline
        qdrant_pipeline.run_pipeline()
```

**关键点**：
- `DisableK8sQdrantComponent.code` 是 Component 的唯一标识
- `add_act()` 方法会将 Component 注册到 Pipeline 的活动节点中

#### 3️⃣ Builder 层 - 构建 Pipeline

**文件**: [`builder.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/flow/engine/bamboo/scene/common/builder.py)

**`add_act()` 方法**：

```python
def add_act(self, act_name, act_component_code, kwargs, ...):
    """添加活动节点到 Pipeline"""
    
    # 1. 创建 ServiceActivity（Pipeline 的活动节点）
    act = ServiceActivity(
        name=act_name,
        component_code=act_component_code,  # ← 存储 Component 的 code
        ...
    )
    
    # 2. 设置活动的输入参数
    act.component.inputs.kwargs = Var(type=Var.PLAIN, value=kwargs)
    act.component.inputs.trans_data = Var(type=Var.SPLICE, value="${trans_data}")
    act.component.inputs.global_data = Var(type=Var.SPLICE, value="${global_data}")
    
    # 3. 将活动节点添加到 Pipeline 流程中
    self.pipe = self.pipe.extend(act)
    
    return act
```

**`run_pipeline()` 方法**：

```python
def run_pipeline(self, ...):
    """运行 Pipeline"""
    
    # 1. 构建 Pipeline 流程树（包含所有的活动节点）
    pipeline = builder.build_tree(self.start_act, id=self.root_id, data=self.global_data)
    
    # 2. 保存流程树到数据库
    FlowTree.objects.create(
        root_id=self.root_id,
        tree=pipeline,
        ...
    )
    
    # 3. 调用 Bamboo Engine 执行 Pipeline
    result = api.run_pipeline(runtime=BambooDjangoRuntime(), pipeline=pipeline)
    
    return True
```

#### 4️⃣ Component 层 - 组件定义

**文件**: `k8s_qdrant_disable.py`

```python
class DisableK8sQdrantComponent(Component):
    """Component 是 Pipeline 组件的定义"""
    
    name = __name__          # 组件名称
    code = "disable_k8s_qdrant"  # ← Component 的唯一标识（code）
    bound_service = DisableK8sQdrantService  # ← 绑定的 Service 类
```

**关键点**：
- `Component` 是 Pipeline 的组件抽象
- `code` 是 Component 的唯一标识，Flow 通过 `code` 来引用 Component
- `bound_service` 指向实际执行逻辑的 Service 类

#### 5️⃣ Service 层 - 实际执行逻辑

**文件**: `k8s_qdrant_disable.py`

```python
class DisableK8sQdrantService(BaseService):
    """Service 包含实际的执行逻辑"""
    
    def _execute(self, data, parent_data):
        """实际执行的方法"""
        
        # 1. 获取全局参数
        global_data = data.get_one_of_inputs("global_data")
        cluster_id = global_data["cluster_id"]
        
        # 2. 调用 API 禁用集群
        cluster_detail = KubernetesApi.cluster_detail({"cluster_id": cluster_id}, use_admin=True)
        
        params = {
            "k8sClusterName": cluster_detail["k8sClusterConfig"]["clusterName"],
            "namespace": cluster_detail["namespace"],
            "clusterName": cluster_detail["clusterName"],
            ...
        }
        KubernetesApi.disable_cluster(params, use_admin=True)
        
        return True
```

### 关键连接点：Bamboo Engine 如何找到 Service？

这是最核心的问题：**Bamboo Engine 如何根据 `component_code` 找到对应的 Service 并执行？**

#### 答案：Pipeline Component Framework 的注册机制

1. **Component 注册**：
   - 所有 Component 都会在 **Pipeline Component Framework** 中注册
   - 注册时使用 `code` 作为唯一标识

2. **执行时的查找流程**：
   ```
   Bamboo Engine 执行 ServiceActivity
     ↓
   读取 ServiceActivity 的 component_code 属性
     ↓
   在 Component Framework 中查找对应的 Component 类
     ↓
   找到 DisableK8sQdrantComponent
     ↓
   获取 bound_service 属性
     ↓
   实例化 DisableK8sQdrantService
     ↓
   调用 service._execute() 方法
   ```

3. **代码层面的执行** (伪代码)：
   ```python
   # Bamboo Engine 内部执行逻辑（简化版）
   def execute_service_activity(activity):
       # 获取 component_code
       component_code = activity.component_code
       
       # 查找 Component 类
       component_class = ComponentFramework.get_component(component_code)
       # ← 这里会找到 DisableK8sQdrantComponent
       
       # 获取绑定的 Service 类
       service_class = component_class.bound_service
       # ← 这里会找到 DisableK8sQdrantService
       
       # 实例化 Service 并调用 _execute
       service = service_class()
       service.execute(data=activity.inputs, parent_data=...)
   ```

### 完整调用链路总结

```
1. QdrantController.qdrant_disable_scene()
   ↓
2. K8sQdrantDisableFlow.deploy_qdrant_flow()
   ↓
3. Builder.add_act(act_component_code=DisableK8sQdrantComponent.code)
   ↓  (创建 ServiceActivity，存储 component_code)
4. Builder.run_pipeline()
   ↓  (构建 Pipeline 树，调用 api.run_pipeline())
5. Bamboo Engine 执行 Pipeline
   ↓  (读取 ServiceActivity 的 component_code)
6. ComponentFramework 根据 code 查找 Component
   ↓  (找到 DisableK8sQdrantComponent)
7. 获取 Component.bound_service
   ↓  (得到 DisableK8sQdrantService)
8. 实例化 Service 并调用 _execute()
   ↓  (执行实际业务逻辑)
9. DisableK8sQdrantService._execute()
   ↓  (调用 KubernetesApi.disable_cluster())
10. 完成集群禁用操作
```

### 关键设计模式

1. **策略模式**：通过 `component_code` 动态查找和执行不同的 Component
2. **注册模式**：所有 Component 在框架中注册，通过 `code` 唯一标识
3. **责任链模式**：Pipeline 将多个活动节点串联起来执行

---

## 4. 参数传递机制详解

### 问题提出

> **问题**：我没看懂这些参数传递和获取的逻辑没看懂，比如 global_data 和 trans_data

### 核心概念对比

| 参数 | 作用 | 生命周期 | 变量类型 | 适用场景 |
|------|------|---------|---------|---------|
| **global_data** | 全局只读参数 | 整个 Pipeline 流程 | `Var.PLAIN` | 存储单据数据、配置信息等 |
| **trans_data** | 流程上下文参数 | 整个 Pipeline 流程 | `Var.SPLICE` | 存储节点间传递的临时数据 |
| **kwargs** | 活动节点私有参数 | 单个活动节点 | `Var.PLAIN` | 存储当前节点的配置参数 |

### global_data - 全局只读参数

#### 定义和初始化

**位置**: [`builder.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/flow/engine/bamboo/scene/common/builder.py) 的 `__init__` 方法

```python
class Builder(object):
    def __init__(self, root_id: str, data: Optional[Dict] = None, ...):
        self.data = data  # 单据传递的数据
        
        # 定义流程数据全局参数 global_data
        self.global_data = Data()
        # 将 self.data 存储为全局参数 ${global_data}
        self.global_data.inputs["${global_data}"] = Var(type=Var.PLAIN, value=self.data)
```

**关键点**：
- `global_data` 是在 **Builder 初始化时** 从 `data` 参数创建的
- `data` 通常来自 **单据数据** (ticket_data)
- 使用 `Var(type=Var.PLAIN, value=self.data)` 表示这是一个 **常量值**

#### 传递到活动节点

**位置**: [`builder.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/flow/engine/bamboo/scene/common/builder.py) 的 `add_act` 方法

```python
def add_act(self, act_name, act_component_code, kwargs, ...):
    act = ServiceActivity(...)
    
    # 将 global_data 作为输入传递给活动节点
    # Var.SPLICE 表示引用全局变量 ${global_data}
    act.component.inputs.global_data = Var(type=Var.SPLICE, value="${global_data}")
```

**关键点**：
- 每个活动节点都会收到 `global_data` 作为输入
- 使用 `Var.SPLICE` 表示 **引用全局变量**，而不是复制值
- 所有节点共享同一个 `global_data`

#### 在 Service 中获取

```python
class DisableK8sQdrantService(BaseService):
    def _execute(self, data, parent_data):
        # 获取全局参数
        global_data = data.get_one_of_inputs("global_data")
        
        # 使用 global_data 中的数据
        cluster_id = global_data["cluster_id"]
        created_by = global_data["created_by"]
```

### trans_data - 流程上下文参数

#### 定义和初始化

**位置**: [`builder.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/flow/engine/bamboo/scene/common/builder.py) 的 `run_pipeline` 方法

```python
def run_pipeline(self, ...):
    # 初始化 trans_data 为 K8sQdrantApplyContext 实例
    self.global_data.inputs["${trans_data}"] = RewritableNode(
        source_act=self.rewritable_node_source_keys, 
        type=Var.SPLICE, 
        value=init_trans_data_class  # 这里是 K8sQdrantApplyContext
    )
```

**关键点**：
- `trans_data` 是一个 **可重写的数据类实例**
- 在 Flow 中指定：`act_kwargs.set_trans_data_dataclass = K8sQdrantApplyContext.__name__`
- 使用 `RewritableNode` 允许在流程执行过程中被重写

#### 在 Service 中获取和使用

```python
class CreateK8sQdrantClusterService(BaseService):
    def _execute(self, data, parent_data) -> bool:
        kwargs = data.get_one_of_inputs("kwargs")
        global_data = data.get_one_of_inputs("global_data")
        trans_data = data.get_one_of_inputs("trans_data")
        
        # 如果 trans_data 还未初始化，则创建实例
        if trans_data is None or trans_data == "${trans_data}":
            # 根据 kwargs 中的类名创建 trans_data 实例
            trans_data = getattr(flow_context, kwargs["set_trans_data_dataclass"])()
        
        # 使用 trans_data 存储临时数据
        namespace = "{}-{}-{}".format("q", global_data["db_app_abbr"], global_data["bk_biz_id"])
        trans_data.namespace = namespace  # ← 写入上下文
        
        # 将更新后的 trans_data 输出
        data.outputs["trans_data"] = trans_data
        
        return True
```

**关键点**：
- `trans_data` 是一个 **数据类实例** (如 `K8sQdrantApplyContext`)
- 可以在节点中 **读取和修改** `trans_data`
- 必须通过 `data.outputs["trans_data"] = trans_data` 将修改后的 `trans_data` 输出
- 下一个节点会收到 **更新后的 `trans_data`**

#### trans_data 的数据类定义

```python
@dataclass()
class K8sQdrantApplyContext:
    """定义 k8s qdrant 集群申请的上下文数据类"""
    
    clb_id: Optional[int] = None
    region_code: Optional[str] = None
    domain: Optional[str] = None
    vpc_id: Optional[str] = None
    clb_detail: Optional[dict] = None
    cluster_id: Optional[int] = None
    namespace: Optional[str] = None
    k8s_cluster_name: Optional[str] = None
    cluster_name: Optional[str] = None
```

### kwargs - 活动节点私有参数

#### 定义和传递

**位置**: `qdrant_disable_flow.py`

```python
class K8sQdrantDisableFlow(K8sQdrantBaseFlow):
    def deploy_qdrant_flow(self):
        # 创建活动节点的参数
        act_kwargs = K8sQdrantActKwargs(bk_cloud_id=self.bk_cloud_id)
        act_kwargs.set_trans_data_dataclass = K8sQdrantApplyContext.__name__
        
        # 添加活动节点，传入 kwargs
        qdrant_pipeline.add_act(
            act_name=_("禁用Qdrant集群"), 
            act_component_code=DisableK8sQdrantComponent.code, 
            kwargs=asdict(act_kwargs)  # ← 转换为字典
        )
```

**关键点**：
- `kwargs` 是 **每个活动节点私有的参数**
- 使用 `Var.PLAIN` 表示 **常量值**，不会被修改
- 通常包含节点的 **配置信息**

### Var.PLAIN vs Var.SPLICE

| 类型 | 含义 | 使用场景 |
|------|------|---------|
| `Var.PLAIN` | 常量值，直接存储 | `global_data` 初始化、`kwargs` |
| `Var.SPLICE` | 引用变量，动态解析 | `global_data` 传递、`trans_data` 传递 |

### 完整参数流转图

```mermaid
graph TD
    A[单据数据 ticket_data] -->|传入| B[Builder.__init__]
    B -->|存储为| C[global_data]
    
    D[Flow 定义] -->|创建| E[K8sQdrantActKwargs]
    E -->|转换为| F[kwargs 字典]
    
    G[run_pipeline] -->|初始化| H[trans_data 实例]
    
    C -->|Var.PLAIN| I[ServiceActivity 1]
    F -->|Var.PLAIN| I
    H -->|Var.SPLICE| I
    
    I -->|执行| J[Service 1._execute]
    J -->|get_one_of_inputs| C
    J -->|get_one_of_inputs| F
    J -->|get_one_of_inputs| H
    J -->|修改并输出| H
    
    H -->|更新后的 trans_data| K[ServiceActivity 2]
    C -->|Var.PLAIN| K
    F2 -->|Var.PLAIN| K
    
    K -->|执行| L[Service 2._execute]
    L -->|get_one_of_inputs| H
```

### 实际案例：Qdrant 申请流程

#### 步骤 1: Flow 定义

```python
class K8sQdrantApplyFlow(K8sQdrantBaseFlow):
    def deploy_qdrant_flow(self):
        qdrant_pipeline = Builder(root_id=self.root_id, data=self.data)
        
        # 定义 kwargs
        act_kwargs = K8sQdrantActKwargs(bk_cloud_id=self.bk_cloud_id)
        act_kwargs.set_trans_data_dataclass = K8sQdrantApplyContext.__name__
        
        # 添加节点 1: 创建集群
        qdrant_pipeline.add_act(
            act_name=_("创建集群"), 
            act_component_code=CreateK8sQdrantClusterComponent.code, 
            kwargs=asdict(act_kwargs)
        )
        
        # 添加节点 2: 申请 CLB
        qdrant_pipeline.add_act(
            act_name=_("创建clb"), 
            act_component_code=ApplyK8sQdrantClbComponent.code, 
            kwargs=asdict(act_kwargs)
        )
        
        qdrant_pipeline.run_pipeline()
```

#### 步骤 2: 节点 1 执行（创建集群）

```python
class CreateK8sQdrantClusterService(BaseService):
    def _execute(self, data, parent_data) -> bool:
        # 获取参数
        global_data = data.get_one_of_inputs("global_data")
        # global_data = {
        #     "cluster_name": "qdrant-test",
        #     "bk_biz_id": 2,
        #     ...
        # }
        
        trans_data = data.get_one_of_inputs("trans_data")
        # trans_data = K8sQdrantApplyContext()  # 空实例
        
        # 执行逻辑
        namespace = "q-{}-2".format(global_data["db_app_abbr"])
        
        # 写入 trans_data
        trans_data.namespace = namespace
        trans_data.cluster_name = global_data["cluster_name"]
        
        # 输出 trans_data
        data.outputs["trans_data"] = trans_data
        
        return True
```

#### 步骤 3: 节点 2 执行（申请 CLB）

```python
class ApplyK8sQdrantClbService(BaseService):
    def _execute(self, data, parent_data) -> bool:
        # 获取参数
        global_data = data.get_one_of_inputs("global_data")
        trans_data = data.get_one_of_inputs("trans_data")
        # trans_data = K8sQdrantApplyContext(
        #     namespace="q-test-2",
        #     cluster_name="qdrant-test",
        #     ...
        # )
        
        # 使用 trans_data 中的数据
        namespace = trans_data.namespace  # ← 从节点 1 传递过来
        
        # 执行逻辑
        clb_id = 789
        
        # 写入 trans_data
        trans_data.clb_id = clb_id
        
        # 输出 trans_data
        data.outputs["trans_data"] = trans_data
        
        return True
```

---

## 5. 扩缩容功能现状分析

### 问题提出

> **问题**：我又有一个新问题，就是 Qdrant 集群的扩缩容和磁盘扩容的调用流程是怎样的，没看到 ticket 有定义呀

### 调查结果：Qdrant 扩缩容和磁盘扩容的调用流程

根据代码分析，发现了一个**非常重要的情况**：

### ❌ Qdrant 的扩缩容功能尚未实现

从代码分析结果来看：

#### 1️⃣ 权限已定义，但功能未实现

在 [`views.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/db_services/kubernetes/qdrant/views.py) 中：

```python
class QdrantHaResourceViewSet(KubernetesResourceViewSet):
    list_perm_actions = [
        ActionEnum.K8S_QDRANT_VIEW,
        ActionEnum.K8S_QDRANT_EDIT,
        ActionEnum.K8S_QDRANT_APPLY,
        ActionEnum.K8S_QDRANT_MODIFY,
        ActionEnum.K8S_QDRANT_DESTROY,
        ActionEnum.K8S_QDRANT_START,
        ActionEnum.K8S_QDRANT_STOP,
        ActionEnum.K8S_QDRANT_RESTART,
        ActionEnum.K8S_QDRANT_POD_DELETE,
        ActionEnum.K8S_QDRANT_SCALE,  # ← 权限已定义
        ActionEnum.K8S_QDRANT_UPGRADE,  # ← 权限已定义
    ]
```

**问题**：权限定义了 `K8S_QDRANT_SCALE` 和 `K8S_QDRANT_UPGRADE`，但**实际功能未实现**。

#### 2️⃣ 缺失的关键组件

对比已实现的 apply 流程，scale 流程**完全缺失**：

| 组件 | Apply（已实现） | Scale（缺失） | Disk Expand（缺失） |
|------|----------------|--------------|-------------------|
| **TicketType 定义** | ✅ `K8S_QDRANT_HA_APPLY` | ❌ 未定义 | ❌ 未定义 |
| **Flow Builder** | ✅ `K8sQdrantApplyFlowBuilder` | ❌ 未实现 | ❌ 未实现 |
| **Flow Param Builder** | ✅ `K8sQdrantApplyFlowParamBuilder` | ❌ 未实现 | ❌ 未实现 |
| **Flow 场景** | ✅ `K8sQdrantApplyFlow` | ❌ 未实现 | ❌ 未实现 |
| **Component** | ✅ `CreateK8sQdrantClusterComponent` | ❌ 未实现 | ❌ 未实现 |

#### 3️⃣ 目录结构对比

**已实现的 Qdrant 功能**：

```
ticket/builders/qdrant/
├── base.py                      # 基础 builder
├── k8s_qdrant_apply.py         # ✅ 申请流程 builder
├── k8s_qdrant_delete.py        # ✅ 删除流程 builder
├── k8s_qdrant_disable.py      # ✅ 停用流程 builder
├── k8s_qdrant_enable.py       # ✅ 启用流程 builder
├── k8s_qdrant_restart.py      # ✅ 重启流程 builder
└── qdrant_apply.py             # ✅ 申请流程参数构建

flow/engine/bamboo/scene/qdrant/
├── qdrant_base_flow.py         # 基础 flow
├── qdrant_apply_flow.py        # ✅ 申请流程
├── qdrant_delete_flow.py       # ✅ 删除流程
├── qdrant_disable_flow.py      # ✅ 停用流程
├── qdrant_enable_flow.py       # ✅ 启用流程
└── qdrant_restart_flow.py      # ✅ 重启流程

flow/plugins/components/collections/qdrant/
├── create_k8s_qdrant_cluster.py         # ✅ 创建集群组件
├── apply_k8s_qdrant_clb.py            # ✅ 申请 CLB 组件
├── get_k8s_qdrant_clb_detail.py       # ✅ 获取 CLB 详情组件
├── qdrant_dns_manage.py               # ✅ DNS 管理组件
├── qdrant_db_meta.py                  # ✅ 元数据管理组件
├── qdrant_sync_cluster.py             # ✅ 同步集群组件
├── expose_k8s_qdrant_service.py      # ✅ 暴露服务组件
└── k8s_qdrant_sync_ticket_id.py      # ✅ 同步单据 ID 组件
```

**缺失的 Qdrant 功能**：

```
# ❌ 以下文件/功能完全不存在：
ticket/builders/qdrant/k8s_qdrant_scale.py        # 扩缩容 builder
ticket/builders/qdrant/k8s_qdrant_disk_expand.py  # 磁盘扩容 builder

flow/engine/bamboo/scene/qdrant/qdrant_scale_flow.py      # 扩缩容流程
flow/engine/bamboo/scene/qdrant/qdrant_disk_expand_flow.py # 磁盘扩容流程

flow/plugins/components/collections/qdrant/scale_k8s_qdrant_cluster.py  # 扩缩容组件
flow/plugins/components/collections/qdrant/expand_k8s_qdrant_disk.py   # 磁盘扩容组件
```

### 为什么会出现这种情况？

**可能的原因**：

1. **功能待开发**：权限定义是前置工作，实际功能还在开发中
2. **复用其他流程**：可能计划复用通用的 K8s 扩缩容流程（但没有找到）
3. **需求优先级低**：扩缩容和磁盘扩容不是核心功能，暂时未实现

### 如果需要实现，应该怎么做？

#### 步骤 1: 定义 TicketType

在 [`ticket/constants.py`](/Users/groobyming/develop/golang/blueking-dbm/dbm-ui/backend/ticket/constants.py) 中添加：

```python
class TicketType(StrStructuredEnum):
    # ... 现有代码 ...
    K8S_QDRANT_HA_APPLY = TicketEnumField("K8S_QDRANT_HA_APPLY", _("Qdrant 集群部署"), register_iam=False)
    K8S_QDRANT_SCALE = TicketEnumField("K8S_QDRANT_SCALE", _("Qdrant 集群扩缩容"), register_iam=False)  # ← 新增
    K8S_QDRANT_DISK_EXPAND = TicketEnumField("K8S_QDRANT_DISK_EXPAND", _("Qdrant 磁盘扩容"), register_iam=False)  # ← 新增
```

#### 步骤 2: 创建 Flow Builder

创建 `ticket/builders/qdrant/k8s_qdrant_scale.py`：

```python
from backend.ticket.builders.qdrant.base import BaseQdrantTicketFlowBuilder
from backend.ticket.builders import FlowParamBuilder

class K8sQdrantScaleFlowParamBuilder(FlowParamBuilder):
    controller = FlowController(name="K8sQdrantScaleController")

class K8sQdrantScaleFlowBuilder(BaseQdrantTicketFlowBuilder):
    serializer = None  # 需要定义序列化器
```

#### 步骤 3: 创建 Flow 场景

创建 `flow/engine/bamboo/scene/qdrant/qdrant_scale_flow.py`：

```python
from backend.flow.engine.bamboo.scene.qdrant.qdrant_base_flow import K8sQdrantBaseFlow
from backend.flow.engine.bamboo.scene.common.builder import Builder

class K8sQdrantScaleFlow(K8sQdrantBaseFlow):
    def scale_qdrant_flow(self):
        qdrant_pipeline = Builder(root_id=self.root_id, data=self.data)
        
        # 添加扩缩容节点
        qdrant_pipeline.add_act(
            act_name=_("扩缩容集群"),
            act_component_code=ScaleK8sQdrantClusterComponent.code,
            kwargs=asdict(act_kwargs)
        )
        
        qdrant_pipeline.run_pipeline()
```

#### 步骤 4: 创建 Component

创建 `flow/plugins/components/collections/qdrant/scale_k8s_qdrant_cluster.py`：

```python
from pipeline.component_framework.component import Component
from pipeline.core.flow.activity import Service

class ScaleK8sQdrantClusterService(BaseService):
    def _execute(self, data, parent_data) -> bool:
        kwargs = data.get_one_of_inputs("kwargs")
        global_data = data.get_one_of_inputs("global_data")
        
        # 调用 K8s API 进行扩缩容
        KubernetesApi.scale_cluster(params)
        return True

class ScaleK8sQdrantClusterComponent(Component):
    name = __name__
    code = "scale_k8s_qdrant_cluster"
    bound_service = ScaleK8sQdrantClusterService
```

### 总结

1. **Qdrant 的扩缩容和磁盘扩容调用流程不存在**
   - ❌ 没有定义 `TicketType`
   - ❌ 没有实现 `Flow Builder`
   - ❌ 没有实现 `Flow 场景`
   - ❌ 没有实现 `Component`

2. **为什么 views.py 中有 `K8S_QDRANT_SCALE` 权限？**
   - 这是**权限预定义**，表示计划支持该功能
   - 但实际功能**尚未实现**

---

## 6. 架构设计总结

### 为什么要从 Controller 调用 Flow？

#### 架构设计理念：分层解耦

```
┌─────────────────────────────────────────────────────────────┐
│  Ticket Layer (单据层)                                      │
│  - 负责接收用户请求                                          │
│  - 参数校验                                                   │
│  - 权限检查                                                   │
└────────────────────┬────────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────────┐
│  Controller Layer (控制器层)                                 │
│  - 流程路由：决定调用哪个 Flow                                │
│  - 参数适配：将 Ticket 数据转换为 Flow 需要的格式             │
│  - 流程组合：可以组合多个 Flow                                │
└────────────────────┬────────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────────┐
│  Flow Layer (流程层)                                         │
│  - 流程编排：定义执行步骤                                     │
│  - 步骤组织：按顺序调用 Component                             │
│  - 条件判断：根据情况跳转                                      │
└────────────────────┬────────────────────────────────────────┘
                     │
                     ↓
┌─────────────────────────────────────────────────────────────┐
│  Component Layer (组件层)                                    │
│  - 具体执行：调用外部 API                                     │
│  - 状态管理：更新数据库                                        │
│  - 错误处理：重试、回滚                                        │
└─────────────────────────────────────────────────────────────┘
```

#### Controller 的作用

```python
class RedisController(BaseController):
    """Redis 实例相关调用"""
    
    def twemproxy_cluster_apply_scene(self):
        """redis twemproxy集群部署场景"""
        # Controller 的职责：
        # 1. 实例化 Flow
        # 2. 调用 Flow 的具体方法
        flow = RedisClusterApplyFlow(root_id=self.root_id, data=self.ticket_data)
        flow.deploy_twemproxy_cluster_flow()
```

**为什么需要 Controller？**

1. **流程路由**：一个 Ticket 可能对应多个 Flow，Controller 根据条件选择调用哪个 Flow
2. **参数适配**：Ticket 的数据格式 ≠ Flow 需要的数据格式，Controller 负责转换
3. **流程组合**：一个复杂的业务可能需要多个 Flow 组合，Controller 可以按顺序调用多个 Flow
4. **复用**：多个 Ticket 可以复用同一个 Controller 方法

### 为什么会有 `backend/components` 和 `flow/plugins/components`？

#### 这是两个完全不同的概念！

##### `backend/components` = **外部 API 调用封装**

**作用**：
- 📡 **调用外部系统 API**
- 🔌 **封装第三方服务接口**
- 🌐 **网络请求处理**

**位置**：
```
backend/components/
├── kubernetes/client.py  ← Kubernetes API 封装
├── job/client.py         ← JOB API 封装
├── cc/client.py          ← CC API 封装
└── ...                   ← 其他外部系统 API
```

**代码示例**：

```python
class _KubernetesApi(BaseApi):
    MODULE = _("k8s 服务")
    BASE = KUBERNETES_APIGW_DOMAIN

    def __init__(self):
        # 定义所有可以调用的 Kubernetes API
        self.create_cluster = self.generate_data_api(
            method="POST",
            url="/v4/dbs/cluster/create",
            description=_("创建集群"),
        )
        
        self.hscaling_component = self.generate_data_api(
            method="POST",
            url="/v4/dbs/opsRequest/hscaling",
            description=_("组件水平扩缩容"),
        )

# 实例化，供其他地方调用
KubernetesApi = _KubernetesApi()
```

##### `flow/plugins/components` = **流程执行组件**

**作用**：
- ⚙️ **Pipeline 流程的执行单元**
- 🔄 **封装一个具体的执行步骤**
- 📊 **管理执行状态和日志**

**位置**：
```
flow/plugins/components/collections/
├── qdrant/
│   ├── create_k8s_qdrant_cluster.py  ← 创建集群组件
│   ├── apply_k8s_qdrant_clb.py      ← 申请 CLB 组件
│   └── ...
├── redis/
│   ├── redis_cluster_apply.py        ← Redis 集群部署组件
│   └── ...
└── ...
```

**代码示例**：

```python
from pipeline.component_framework.component import Component
from pipeline.core.flow.activity import Service
from backend.components import KubernetesApi  # ← 导入外部 API 封装

class CreateK8sQdrantClusterService(BaseService):
    """调用 dbs 创建接口创建 qdrant 集群"""
    
    def _execute(self, data, parent_data) -> bool:
        # 1. 获取输入参数
        kwargs = data.get_one_of_inputs("kwargs")
        global_data = data.get_one_of_inputs("global_data")
        
        # 2. 参数转换
        params = {
            "k8sClusterName": global_data["k8s_cluster_name"],
            "namespace": namespace,
            # ... 更多参数
        }
        
        # 3. 调用外部 API（使用 backend/components 中的封装）
        KubernetesApi.create_cluster(params)  # ← 这里调用了 components 中的 API
        
        # 4. 返回结果
        return True

class CreateK8sQdrantClusterComponent(Component):
    """Component 是 Pipeline 框架的执行单元"""
    name = __name__
    code = "create_k8s_qdrant_cluster"
    bound_service = CreateK8sQdrantClusterService
```

#### 对比总结

| 维度 | `backend/components` | `flow/plugins/components` |
|------|---------------------|---------------------------|
| **本质** | 外部 API 调用封装 | Pipeline 执行组件 |
| **作用** | 封装第三方系统接口 | 封装流程执行步骤 |
| **调用对象** | HTTP API、RPC API | Pipeline 框架 |
| **是否被调用** | 被 Flow Component 调用 | 被 Flow 调用 |
| **是否关心流程** | ❌ 不关心 | ✅ 关心（是流程的一部分） |
| **示例** | `KubernetesApi.create_cluster()` | `CreateK8sQdrantClusterComponent` |

#### 调用关系图

```
Ticket (单据)
  ↓
Controller (流程控制器)
  ↓
Flow (流程编排)
  ↓
Component (flow/plugins/components) ← 流程执行组件
  ↓
调用 backend/components 中的 API 封装
  ↓
外部系统 API (Kubernetes、JOB 等)
```

#### 为什么这样设计？

1. **单一职责原则**：
   - `backend/components` 只负责**调用外部 API**
   - `flow/plugins/components` 只负责**流程步骤执行**

2. **复用性**：
   - `backend/components` 可以被多个 Component 复用
   - 例如：`KubernetesApi.create_cluster()` 可以被多个 Component 调用

3. **可测试性**：
   - `backend/components` 可以单独测试 API 调用
   - `flow/plugins/components` 可以单独测试流程步骤

4. **清晰的分层**：
   - API 封装层 ≠ 业务流程层
   - 修改 API 调用逻辑不影响业务流程
   - 修改业务流程不影响 API 调用逻辑

---

## 总结

本文档从实际开发中的问题出发，逐步深入分析了 Qdrant 模块的架构设计，包括：

1. **视图层分析**：发现 Qdrant 模块目前只实现了查看操作
2. **URL 路由逻辑**：理解了 DRF Router 的自动路由机制
3. **调用链路**：掌握了从 Controller 到 Component 的完整调用流程
4. **参数传递**：理解了 `global_data`、`trans_data` 和 `kwargs` 的作用和区别
5. **功能现状**：发现扩缩容功能尚未实现
6. **架构设计**：理解了分层解耦的设计理念和 `backend/components` 与 `flow/plugins/components` 的区别

希望这份文档能帮助你更好地理解整个项目的架构设计！

---

**文档版本**: v1.0  
**最后更新**: 2026-06-28  
**作者**: Groobyming
