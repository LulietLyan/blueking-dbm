# Qdrant 数据库部署流程与扩缩容开发指南

## 1. Qdrant 部署流程详细数据分析

### 1.1 部署流程概述

Qdrant 向量数据库的部署是通过 DBM 的工单系统和 Flow 流程引擎实现的。整个部署流程涉及多个系统组件的协同工作。

**部署流程架构图：**

```
┌─────────────────────────────────────────────────────────────────────────┐
│                          前端 (Vue 3)                                  │
│  1. 填写部署表单 (集群名称、配置、规格等)                              │
│  2. 提交部署工单                                                      │
└────────────────────────────────┬────────────────────────────────────────┘
                                 │ HTTP Request
┌────────────────────────────────▼────────────────────────────────────────┐
│                      DBM-UI Backend                                     │
│  ┌─────────────────────────────────────────────────────────────────┐  │
│  │  1. Ticket 创建 (K8S_QDRANT_HA_APPLY)                        │  │
│  │  2. Builder 构建流程 (K8sQdrantApplyFlowBuilder)              │  │
│  │  3. Flow 流程执行 (K8sQdrantApplyFlow)                       │  │
│  └─────────────────────────────────────────────────────────────────┘  │
└────────────────────────────────┬────────────────────────────────────────┘
                                 │ API Calls
┌────────────────────────────────▼────────────────────────────────────────┐
│                      dbm-service (k8s-dbs)                            │
│  ┌─────────────────────────────────────────────────────────────────┐  │
│  │  1. POST /v4/dbs/cluster/create     (创建集群)                │  │
│  │  2. POST /v4/dbs/clb/create        (申请 CLB)                │  │
│  │  3. POST /v4/dbs/clb/get          (获取 CLB 详情)            │  │
│  │  4. POST /v4/dbs/opsRequest/expose (暴露服务)                 │  │
│  └─────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────┘
                                 │
┌────────────────────────────────▼────────────────────────────────────────┐
│                      Kubernetes Cluster                                  │
│  ┌─────────────────────────────────────────────────────────────────┐  │
│  │  - Qdrant StatefulSet/Deployment                               │  │
│  │  - CLB (LoadBalancer)                                         │  │
│  │  - Service (ClusterIP/NodePort)                               │  │
│  │  - ConfigMap/Secret                                            │  │
│  └─────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────┘
```

### 1.2 部署流程详细步骤

#### 步骤 1: 创建工单

**API 入口：** `POST /apis/tickets/`

**请求参数示例：**
```json
{
    "ticket_type": "K8S_QDRANT_HA_APPLY",
    "remark": "部署 Qdrant 集群",
    "details": {
        "creator": "admin",
        "bk_app_abbr": "qdrant-test",
        "bk_biz_name": "测试业务",
        "bk_cloud_id": 0,
        "bk_cloud_region": "ap-guangzhou",
        "city_code": "sz",
        "k8s_cluster_name": "bcs-test",
        "major_version": "1.7.4",
        "db_version": "1.7.4",
        "cluster_type": "QdrantHA",
        "cluster_name": "qdrant-test-001",
        "cluster_alias": "测试集群",
        "component_list": [
            {
                "component_name": "qdrant",
                "replicas": 3,
                "request_cpu": "1000m",
                "request_memory": "2Gi",
                "storage": "50Gi"
            }
        ]
    }
}
```

**后端处理流程：**

1. **Serializer 验证** (`K8sQdrantApplyDetailSerializer`)
   - 验证必填字段
   - 验证资源格式 (CPU、内存、存储)
   - 验证副本数等参数

2. **Builder 构建** (`K8sQdrantApplyFlowBuilder`)
   - 注册到 `BuilderFactory`
   - 定义工单流程：ITSM 审批 → 执行流程
   - 创建 Flow 流程实例

3. **Flow 参数构建** (`K8sQdrantApplyFlowParamBuilder`)
   - 将 ticket.details 转换为 Flow 参数
   - 设置 controller 为 `QdrantController.qdrant_apply_scene`

#### 步骤 2: 执行部署流程

**Flow 流程定义：** `K8sQdrantApplyFlow.deploy_qdrant_flow()`

**流程步骤详解：**

```
┌─────────────────────────────────────────────────────────────────────────┐
│                       部署流程 Pipeline                                 │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 1: 创建集群                                                     │
│    Component: CreateK8sQdrantClusterComponent                          │
│    API: POST /v4/dbs/cluster/create                                   │
│    Description: 调用 dbm-service 创建 Qdrant 集群                     │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 2: 申请 CLB                                                    │
│    Component: ApplyK8sQdrantClbComponent                              │
│    API: POST /v4/dbs/clb/create                                       │
│    Description: 为集群申请负载均衡器                                  │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 3: 查询 CLB 详情                                               │
│    Component: GetK8sQdrantClbDetailComponent                          │
│    API: POST /v4/dbs/clb/get                                         │
│    Description: 获取 CLB 的 VIP 和状态                                │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 4: 添加域名                                                    │
│    Component: QdrantDnsManageComponent                                │
│    Description: 创建 DNS 域名解析 (qdrant.{app}.{biz}.db)            │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 5: 添加元数据到 DBMeta                                         │
│    Component: QdrantDBMetaComponent                                    │
│    Description: 将集群信息写入 DBM 元数据数据库                       │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 6: 回写集群 ID                                                 │
│    Component: QdrantSyncClusterComponent                               │
│    Description: 将 DBM 的集群 ID 同步给 dbm-service                  │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 7: 暴露服务                                                    │
│    Component: ExposeK8sQdrantServiceComponent                         │
│    API: POST /v4/dbs/opsRequest/expose                                │
│    Description: 暴露集群服务端口                                       │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 8: 同步 ticketId                                               │
│    Component: K8sQdrantSyncTicketIdComponent                          │
│    API: PUT /v4/dbs/metadata/cluster_operation_log                     │
│    Description: 将工单 ID 同步给 dbm-service 用于日志关联             │
└─────────────────────────────────────────────────────────────────────────┘
```

### 1.3 关键数据结构

#### K8sQdrantActKwargs (流程参数)

```python
@dataclass()
class K8sQdrantActKwargs:
    """Qdrant 活动节点的参数"""
    bk_cloud_id: int                                          # 云区域 ID
    set_trans_data_dataclass: str = None                      # 上下文数据类名称
```

#### K8sQdrantApplyContext (上下文数据)

```python
@dataclass()
class K8sQdrantApplyContext:
    """Qdrant 集群申请的上下文数据"""
    clb_id: Optional[int] = None              # CLB ID
    region_code: Optional[str] = None          # 区域代码
    domain: Optional[str] = None              # 域名
    vpc_id: Optional[str] = None              # VPC ID
    clb_detail: Optional[dict] = None         # CLB 详情
    cluster_id: Optional[int] = None          # 集群 ID
    namespace: Optional[str] = None           # K8s 命名空间
    k8s_cluster_name: Optional[str] = None   # K8s 集群名称
    cluster_name: Optional[str] = None        # 集群名称
```

#### 创建集群 API 参数

```python
# KubernetesApi.create_cluster(params) 的参数结构
{
    "k8sClusterName": "bcs-test",           # K8s 集群名称
    "namespace": "qd-qdrant-test-12345",    # 命名空间 (格式: qd-{app_abbr}-{biz_id})
    "clusterName": "qdrant-test-001",       # 集群名称
    "clusterAlias": "测试集群",              # 集群别名
    "storageAddonType": "qdrant",           # 存储插件类型
    "storageAddonVersion": "1.7.4",        # 插件版本
    "addonClusterVersion": "1.7.4",        # 集群版本
    "topoName": "cluster",                   # 拓扑名称
    "terminationPolicy": "Delete",           # 终止策略
    "bkBizId": 12345,                      # 业务 ID
    "bkBizName": "测试业务",                 # 业务名称
    "bkAppAbbr": "qdrant-test",            # 应用缩写
    "componentList": [                       # 组件列表
        {
            "componentName": "qdrant",
            "version": "1.7.4",
            "replicas": 3,
            "request": {
                "cpu": "1000m",
                "memory": "2Gi"
            },
            "limit": {
                "cpu": "2000m",
                "memory": "4Gi"
            },
            "volumeClaimTemplates": {
                "accessModes": ["ReadWriteOnce"],
                "storage": "50Gi",
                "storageClassName": "cbs",
                "volumeMode": "Filesystem"
            }
        }
    ],
    "async_to_dbm": False,
    "bk_username": "admin",
    "tags": ["bkbase", "dbs"],
    "observeConfig": {
        "bkLogConfig": {"enabled": False},
        "svcMonitor": {"enabled": True, "interval": "60s", "labels": {}}
    }
}
```

### 1.4 调用 dbm-service (k8s-dbs) 的方式

#### 调用封装层

**文件位置：** `backend/components/kubernetes/client.py`

```python
from ..base import BaseApi
from ..domains import KUBERNETES_APIGW_DOMAIN

class _KubernetesApi(BaseApi):
    MODULE = _("k8s 服务")
    BASE = KUBERNETES_APIGW_DOMAIN
    
    def __init__(self):
        # 定义所有 API 方法
        self.create_cluster = self.generate_data_api(...)
        self.hscaling_component = self.generate_data_api(...)
        self.vscaling_component = self.generate_data_api(...)
        # ...
        
KubernetesApi = _KubernetesApi()
```

#### 调用示例

```python
from backend.components import KubernetesApi

# 创建集群
params = {...}  # 如上所述的参数结构
KubernetesApi.create_cluster(params)

# 水平扩缩容
params = {
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "replicas": 5,  # 目标副本数
    "async_to_dbm": False,
    "bk_username": "admin"
}
KubernetesApi.hscaling_component(params)

# 垂直扩容 (升降配)
params = {
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "resources": {
        "request": {"cpu": "2000m", "memory": "4Gi"},
        "limit": {"cpu": "4000m", "memory": "8Gi"}
    },
    "async_to_dbm": False,
    "bk_username": "admin"
}
KubernetesApi.vscaling_component(params)
```

## 2. Qdrant 扩缩容功能开发指南

### 2.1 扩缩容功能需求分析

Qdrant 扩缩容功能包括：
1. **水平扩容**：增加副本数 (replicas)
2. **水平缩容**：减少副本数 (replicas)
3. **垂直扩容**：增加资源规格 (CPU、内存)
4. **垂直缩容**：降低资源规格 (CPU、内存)
5. **磁盘扩容**：增加存储容量

### 2.2 开发流程总览

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    扩缩容功能开发步骤                                   │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 1: 定义单据类型                                                 │
│    - 在 TicketType 中添加新的单据类型                                  │
│    - 如: K8S_QDRANT_HA_SCALING                                       │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 2: 实现 Serializer                                              │
│    - 定义请求参数验证                                                  │
│    - 文件路径: ticket/builders/qdrant/k8s_qdrant_scaling.py           │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 3: 实现 FlowParamBuilder                                         │
│    - 将单据详情转换为流程参数                                          │
│    - 设置对应的 Controller 方法                                        │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 4: 实现 TicketFlowBuilder                                       │
│    - 定义工单流程 (审批 → 执行)                                       │
│    - 注册到 BuilderFactory                                             │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 5: 实现 Controller 方法                                         │
│    - 在 QdrantController 中添加扩缩容方法                             │
│    - 文件路径: flow/engine/controller/qdrant.py                       │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 6: 实现 Flow 流程                                               │
│    - 定义扩缩容的具体流程步骤                                          │
│    - 文件路径: flow/engine/bamboo/scene/qdrant/qdrant_scaling_flow.py │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 7: 实现 Component                                               │
│    - 调用 dbm-service 的扩缩容 API                                    │
│    - 文件路径: flow/plugins/components/collections/qdrant/              │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 8: 实现 ViewSet (可选)                                          │
│    - 如果需要新的 API 接口                                             │
│    - 文件路径: db_services/kubernetes/qdrant/views.py                 │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 9: 注册路由                                                     │
│    - 在 urls.py 中注册新的 API 路径                                   │
├─────────────────────────────────────────────────────────────────────────┤
│  Step 10: 前端界面开发                                                │
│    - 创建扩缩容表单页面                                               │
│    - 提交工单并展示进度                                               │
└─────────────────────────────────────────────────────────────────────────┘
```

### 2.3 详细开发步骤

#### Step 1: 定义单据类型

**文件位置：** `backend/ticket/constants.py`

```python
class TicketType:
    # ... 现有类型
    
    # Qdrant 扩缩容
    K8S_QDRANT_HA_SCALING = "K8S_QDRANT_HA_SCALING"  # 添加这一行
```

#### Step 2: 实现 Serializer

**新建文件：** `backend/ticket/builders/qdrant/k8s_qdrant_scaling.py`

```python
# -*- coding: utf-8 -*-
"""
Qdrant 扩缩容单据序列化器和构建器
"""
from django.utils.translation import gettext_lazy as _
from rest_framework import serializers

from backend.db_meta.enums import ClusterType
from backend.flow.engine.controller.qdrant import QdrantController
from backend.iam_app.dataclass.actions import ActionEnum
from backend.ticket import builders
from backend.ticket.builders.common.base import TicketBaseValidateSerializerMixin
from backend.ticket.builders.qdrant.base import BaseQdrantTicketFlowBuilder
from backend.ticket.constants import TicketType


class K8sQdrantScalingDetailSerializer(TicketBaseValidateSerializerMixin, serializers.Serializer):
    """Qdrant 扩缩容单据参数验证"""
    
    class ScalingInfo(serializers.Serializer):
        """扩缩容信息"""
        cluster_id = serializers.IntegerField(help_text=_("集群 ID"))
        scaling_type = serializers.ChoiceField(
            help_text=_("扩缩容类型"),
            choices=["hscaling", "vscaling", "vexpansion"]  # 水平扩容、垂直扩容、磁盘扩容
        )
        # 水平扩缩容参数
        replicas = serializers.IntegerField(
            help_text=_("目标副本数"),
            required=False,
            min_value=1
        )
        # 垂直扩容参数
        request_cpu = serializers.CharField(
            help_text=_("请求 CPU"),
            required=False
        )
        request_memory = serializers.CharField(
            help_text=_("请求内存"),
            required=False
        )
        limit_cpu = serializers.CharField(
            help_text=_("限制 CPU"),
            required=False
        )
        limit_memory = serializers.CharField(
            help_text=_("限制内存"),
            required=False
        )
        # 磁盘扩容参数
        storage = serializers.CharField(
            help_text=_("存储大小"),
            required=False
        )
    
    scaling_infos = serializers.ListField(
        help_text=_("扩缩容信息列表"),
        child=ScalingInfo()
    )
    remark = serializers.CharField(
        help_text=_("备注"),
        required=False,
        allow_blank=True,
        default=""
    )


class K8sQdrantScalingFlowParamBuilder(builders.FlowParamBuilder):
    """Qdrant 扩缩容流程参数构建器"""
    controller = QdrantController.qdrant_scaling_scene
    
    def format_ticket_data(self):
        """格式化单据数据"""
        # 可以在这里对参数进行转换或补充
        pass


@builders.BuilderFactory.register(
    TicketType.K8S_QDRANT_HA_SCALING,
    is_apply=False,  # 不是部署类单据
    is_recycle=False,  # 不是回收类单据
    cluster_type=ClusterType.K8sQdrantHa,
    iam=ActionEnum.K8S_QDRANT_SCALING,  # 需要在 ActionEnum 中定义
)
class K8sQdrantScalingFlowBuilder(BaseQdrantTicketFlowBuilder):
    """Qdrant 扩缩容工单构建器"""
    serializer = K8sQdrantScalingDetailSerializer
    inner_flow_builder = K8sQdrantScalingFlowParamBuilder
    inner_flow_name = _("Qdrant 扩缩容执行")
    default_need_itsm = True  # 需要审批
    default_need_manual_confirm = False  # 不需要人工确认
```

#### Step 3: 实现 Controller 方法

**文件位置：** `backend/flow/engine/controller/qdrant.py`

```python
class QdrantController(BaseController):
    """Qdrant 实例相关调用"""
    
    # ... 现有方法
    
    def qdrant_scaling_scene(self):
        """
        Qdrant 扩缩容流程
        """
        from backend.flow.engine.bamboo.scene.qdrant.qdrant_scaling_flow import K8sQdrantScalingFlow
        flow = K8sQdrantScalingFlow(root_id=self.root_id, data=self.ticket_data)
        flow.deploy_qdrant_scaling_flow()
```

#### Step 4: 实现 Flow 流程

**新建文件：** `backend/flow/engine/bamboo/scene/qdrant/qdrant_scaling_flow.py`

```python
# -*- coding: utf-8 -*-
"""
Qdrant 扩缩容流程
"""
import logging.config
from dataclasses import asdict
from typing import Dict, Optional

from django.utils.translation import gettext as _

from backend.flow.consts import DnsOpType
from backend.flow.engine.bamboo.scene.common.builder import Builder
from backend.flow.engine.bamboo.scene.qdrant.qdrant_base_flow import K8sQdrantBaseFlow
from backend.flow.plugins.components.collections.qdrant.qdrant_scaling_component import (
    QdrantScalingComponent,
)
from backend.flow.plugins.components.collections.qdrant.qdrant_db_meta import QdrantDBMetaComponent
from backend.flow.utils.qdrant.qdrant_context_dataclass import K8sQdrantActKwargs, K8sQdrantApplyContext

logger = logging.getLogger("flow")


class K8sQdrantScalingFlow(K8sQdrantBaseFlow):
    """
    构建 Qdrant 扩缩容流程
    """

    def __init__(self, root_id: str, data: Optional[Dict]):
        """
        :param root_id: 任务流程定义的 root_id
        :param data: 单据传递过来的参数列表
        """
        super().__init__(root_id, data)

    def deploy_qdrant_scaling_flow(self):
        """
        执行 Qdrant 扩缩容
        """
        # Builder 传参
        qdrant_pipeline = Builder(root_id=self.root_id, data=self.data)
        act_kwargs = K8sQdrantActKwargs(bk_cloud_id=self.bk_cloud_id)
        act_kwargs.set_trans_data_dataclass = K8sQdrantApplyContext.__name__

        # 根据扩缩容类型添加不同的 act
        scaling_infos = self.data.get("scaling_infos", [])
        
        for scaling_info in scaling_infos:
            scaling_type = scaling_info.get("scaling_type")
            
            if scaling_type == "hscaling":
                # 水平扩缩容
                qdrant_pipeline.add_act(
                    act_name=_("水平扩缩容"),
                    act_component_code=QdrantScalingComponent.code,
                    kwargs={**asdict(act_kwargs), "scaling_type": "hscaling"}
                )
            elif scaling_type == "vscaling":
                # 垂直扩容 (升降配)
                qdrant_pipeline.add_act(
                    act_name=_("垂直扩容"),
                    act_component_code=QdrantScalingComponent.code,
                    kwargs={**asdict(act_kwargs), "scaling_type": "vscaling"}
                )
            elif scaling_type == "vexpansion":
                # 磁盘扩容
                qdrant_pipeline.add_act(
                    act_name=_("磁盘扩容"),
                    act_component_code=QdrantScalingComponent.code,
                    kwargs={**asdict(act_kwargs), "scaling_type": "vexpansion"}
                )

        # 更新元数据
        qdrant_pipeline.add_act(
            act_name=_("更新元数据"),
            act_component_code=QdrantDBMetaComponent.code,
            kwargs=asdict(act_kwargs)
        )

        qdrant_pipeline.run_pipeline()
```

#### Step 5: 实现 Component

**新建文件：** `backend/flow/plugins/components/collections/qdrant/qdrant_scaling_component.py`

```python
# -*- coding: utf-8 -*-
"""
Qdrant 扩缩容组件
"""
import logging.config
from typing import List

from pipeline.component_framework.component import Component
from pipeline.core.flow.activity import Service

import backend.flow.utils.qdrant.qdrant_context_dataclass as flow_context
from backend.components import KubernetesApi
from backend.flow.plugins.components.collections.common.base_service import BaseService

logger = logging.getLogger("flow")


class QdrantScalingService(BaseService):
    """
    Qdrant 扩缩容服务
    """

    def _execute(self, data, parent_data) -> bool:
        kwargs = data.get_one_of_inputs("kwargs")
        global_data = data.get_one_of_inputs("global_data")
        trans_data = data.get_one_of_inputs("trans_data")
        
        if trans_data is None or trans_data == "${trans_data}":
            trans_data = getattr(flow_context, kwargs["set_trans_data_dataclass"])()

        scaling_infos = global_data.get("scaling_infos", [])
        
        for scaling_info in scaling_infos:
            cluster_id = scaling_info.get("cluster_id")
            scaling_type = scaling_info.get("scaling_type")
            
            # 获取集群信息
            cluster = self.get_cluster_info(cluster_id)
            
            if scaling_type == "hscaling":
                # 水平扩缩容
                params = {
                    "k8sClusterName": cluster.k8s_cluster_name,
                    "namespace": cluster.namespace,
                    "clusterName": cluster.name,
                    "componentName": "qdrant",
                    "replicas": scaling_info.get("replicas"),
                    "async_to_dbm": False,
                    "bk_username": global_data["creator"],
                }
                KubernetesApi.hscaling_component(params)
                
            elif scaling_type == "vscaling":
                # 垂直扩容
                params = {
                    "k8sClusterName": cluster.k8s_cluster_name,
                    "namespace": cluster.namespace,
                    "clusterName": cluster.name,
                    "componentName": "qdrant",
                    "resources": {
                        "request": {
                            "cpu": scaling_info.get("request_cpu"),
                            "memory": scaling_info.get("request_memory"),
                        },
                        "limit": {
                            "cpu": scaling_info.get("limit_cpu"),
                            "memory": scaling_info.get("limit_memory"),
                        },
                    },
                    "async_to_dbm": False,
                    "bk_username": global_data["creator"],
                }
                KubernetesApi.vscaling_component(params)
                
            elif scaling_type == "vexpansion":
                # 磁盘扩容
                params = {
                    "k8sClusterName": cluster.k8s_cluster_name,
                    "namespace": cluster.namespace,
                    "clusterName": cluster.name,
                    "componentName": "qdrant",
                    "storage": scaling_info.get("storage"),
                    "async_to_dbm": False,
                    "bk_username": global_data["creator"],
                }
                KubernetesApi.vexpansion_component(params)

        data.outputs["trans_data"] = trans_data
        return True

    def get_cluster_info(self, cluster_id):
        """获取集群信息"""
        from backend.db_meta.models import Cluster
        return Cluster.objects.get(id=cluster_id)

    def inputs_format(self) -> List:
        return [
            Service.InputItem(name="kwargs", key="kwargs", type="dict", required=True),
            Service.InputItem(name="global_data", key="global_data", type="dict", required=True),
        ]


class QdrantScalingComponent(Component):
    name = __name__
    code = "qdrant_scaling"
    bound_service = QdrantScalingService
```

#### Step 6: 添加权限动作定义

**文件位置：** `backend/iam_app/dataclass/actions.py`

```python
class ActionEnum(Enum):
    # ... 现有权限
    
    # Qdrant 扩缩容权限
    K8S_QDRANT_SCALING = "k8s_qdrant_scaling"
```

#### Step 7: 注册路由 (如果需要新的 API)

**文件位置：** `backend/db_services/kubernetes/qdrant/urls.py`

```python
from django.urls import path
from . import views

urlpatterns = [
    # ... 现有路由
    path("scaling/", views.QdrantHaResourceViewSet.as_view({"post": "scaling"})),
]
```

#### Step 8: 更新前端界面

1. 在前端创建扩缩容表单页面
2. 调用后端 API 提交工单
3. 展示工单执行进度

### 2.4 测试验证

#### 单元测试

```python
# 测试文件位置: backend/tests/ticket/builders/qdrant/test_k8s_qdrant_scaling.py

class TestK8sQdrantScaling(TestCase):
    def test_serializer_validation(self):
        """测试参数验证"""
        
    def test_flow_param_builder(self):
        """测试流程参数构建"""
        
    def test_ticket_builder(self):
        """测试工单构建"""
```

#### 集成测试

1. 创建测试工单
2. 验证流程执行
3. 检查集群状态
4. 验证元数据更新

## 3. 调用 dbm-service (k8s-dbs) API 详解

### 3.1 API 客户端封装

**文件位置：** `backend/components/kubernetes/client.py`

DBM 使用 `BaseApi` 作为所有外部 API 调用的基类，它通过 `generate_data_api` 方法动态生成 API 调用方法。

#### BaseApi 核心实现

```python
class BaseApi:
    def generate_data_api(self, method, url, description):
        """
        生成 API 调用方法
        :param method: HTTP 方法 (GET, POST, PUT, DELETE)
        :param url: API 路径
        :param description: API 描述
        """
        def api_call(self, data=None, **kwargs):
            # 构造完整 URL
            full_url = self.BASE + url.format(**kwargs)
            
            # 发送 HTTP 请求
            response = requests.request(
                method=method,
                url=full_url,
                json=data,
                headers=self.get_headers(),
                timeout=30
            )
            
            # 处理响应
            if response.status_code != 200:
                raise ApiResultError(f"API call failed: {response.text}")
            
            return response.json()
        
        return api_call
```

### 3.2 扩缩容相关 API

#### 水平扩缩容 API

**接口：** `POST /v4/dbs/opsRequest/hscaling`

**参数示例：**
```json
{
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "replicas": 5,
    "async_to_dbm": false,
    "bk_username": "admin"
}
```

**调用代码示例：**
```python
from backend.components import KubernetesApi

params = {
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "replicas": 5,
    "async_to_dbm": False,
    "bk_username": "admin"
}

try:
    result = KubernetesApi.hscaling_component(params)
    print(f"扩缩容成功: {result}")
except Exception as e:
    print(f"扩缩容失败: {e}")
```

#### 垂直扩容 API

**接口：** `POST /v4/dbs/opsRequest/vscaling`

**参数示例：**
```json
{
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "resources": {
        "request": {
            "cpu": "2000m",
            "memory": "4Gi"
        },
        "limit": {
            "cpu": "4000m",
            "memory": "8Gi"
        }
    },
    "async_to_dbm": false,
    "bk_username": "admin"
}
```

**调用代码示例：**
```python
params = {
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "resources": {
        "request": {"cpu": "2000m", "memory": "4Gi"},
        "limit": {"cpu": "4000m", "memory": "8Gi"}
    },
    "async_to_dbm": False,
    "bk_username": "admin"
}

result = KubernetesApi.vscaling_component(params)
```

#### 磁盘扩容 API

**接口：** `POST /v4/dbs/opsRequest/vexpansion`

**参数示例：**
```json
{
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "storage": "100Gi",
    "async_to_dbm": false,
    "bk_username": "admin"
}
```

**调用代码示例：**
```python
params = {
    "k8sClusterName": "bcs-test",
    "namespace": "qd-qdrant-test-12345",
    "clusterName": "qdrant-test-001",
    "componentName": "qdrant",
    "storage": "100Gi",
    "async_to_dbm": False,
    "bk_username": "admin"
}

result = KubernetesApi.vexpansion_component(params)
```

### 3.3 错误处理

```python
from backend.exceptions import ApiResultError

try:
    result = KubernetesApi.hscaling_component(params)
except ApiResultError as e:
    # API 调用失败
    logger.error(f"扩缩容 API 调用失败: {e}")
    # 处理错误逻辑
```

### 3.4 异步调用支持

某些操作可能支持异步执行 (设置 `async_to_dbm: True`)：

```python
params = {
    # ... 其他参数
    "async_to_dbm": True,  # 异步执行
}

result = KubernetesApi.hscaling_component(params)
# result 中包含任务 ID，可以用于查询任务状态
```

## 4. 总结

### 4.1 关键点回顾

1. **部署流程**：通过 Ticket + Flow 实现，涉及多个系统组件的协同
2. **扩缩容开发**：需要新增单据类型、序列化器、构建器、流程、组件等
3. **API 调用**：通过 `KubernetesApi` 客户端封装调用 dbm-service

### 4.2 开发建议

1. **参考现有实现**：参考 `k8s_qdrant_apply.py` 等现有实现
2. **充分测试**：确保各个环节都能正确执行
3. **错误处理**：妥善处理 API 调用失败的情况
4. **权限控制**：确保新增功能有正确的权限控制
5. **文档完善**：及时更新 API 文档和开发文档

### 4.3 常见问题

1. **Q: 如何调试 Flow 流程?**
   A: 可以在 Flow 的 `_execute` 方法中添加日志，或者查看 Django 日志

2. **Q: 如何模拟 API 调用失败?**
   A: 可以在 Component 中主动抛出异常来测试错误处理

3. **Q: 如何查看工单执行状态?**
   A: 可以通过 Ticket 和 Flow 的 API 查询状态

## 5. 参考资源

- DBM 项目文档: `/docs/analysis/`
- Django 官方文档: https://docs.djangoproject.com/
- Django REST Framework: https://www.django-rest-framework.org/
- 蓝鲸 PaaS 开发文档: https://bk.tencent.com/docs/
