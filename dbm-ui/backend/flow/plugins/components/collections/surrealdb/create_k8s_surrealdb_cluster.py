# -*- coding: utf-8 -*-
"""
TencentBlueKing is pleased to support the open source community by making 蓝鲸智云-DB管理系统(BlueKing-BK-DBM) available.
Copyright (C) 2017-2023 THL A29 Limited, a Tencent company. All rights reserved.
Licensed under the MIT License (the "License"); you may not use this file except in compliance with the License.
You may obtain a copy of the License at https://opensource.org/licenses/MIT
Unless required by applicable law or agreed to in writing, software distributed under the License is distributed on
an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the License for the
specific language governing permissions and limitations under the License.
"""

import logging
from typing import List

from pipeline.component_framework.component import Component
from pipeline.core.flow.activity import Service

import backend.flow.utils.surrealdb.surrealdb_context_dataclass as flow_context
from backend.components import KubernetesApi
from backend.flow.plugins.components.collections.common.base_service import BaseService

logger = logging.getLogger("flow")


# pd / tikv 默认兼容版本
_PD_TIKV_DEFAULT_VERSION = "8.5.2"


def _normalize_version(version: str) -> str:
    """补齐三位版本号，例如 1.0 -> 1.0.0"""
    if not version:
        return ""
    return f"{version}.0" if version.count(".") == 1 else version


class CreateK8sSurrealdbClusterService(BaseService):
    """
    调用dbs创建接口创建surrealdb集群
    """

    def _execute(self, data, parent_data) -> bool:
        kwargs = data.get_one_of_inputs("kwargs")
        global_data = data.get_one_of_inputs("global_data")
        trans_data = data.get_one_of_inputs("trans_data")
        if trans_data is None or trans_data == "${trans_data}":
            trans_data = getattr(flow_context, kwargs["set_trans_data_dataclass"])()

        # namespace 前缀改为 sr
        namespace = "{}-{}-{}".format("sr", global_data["db_app_abbr"], global_data["bk_biz_id"])

        topo_name = "surreal-tikv"

        component_list = []
        for item in global_data["component_list"]:
            component_name = item["component_name"]

           
            if component_name == "surreal":
                version = _normalize_version(item.get("version") or global_data.get("db_version", ""))
            else:
                version = _normalize_version(item.get("version") or _PD_TIKV_DEFAULT_VERSION)

            component = {
                "componentName": component_name,
                "version": version,
                "replicas": item["replicas"],
                "request": {
                    "cpu": item["request_cpu"],
                    "memory": item["request_memory"],
                },
                "limit": {
                    "cpu": item.get("limit_cpu", item["request_cpu"]),
                    "memory": item.get("limit_memory", item["request_memory"]),
                },
            }

           
            if item.get("storage"):
                component["volumeClaimTemplates"] = {
                    "accessModes": ["ReadWriteOnce"],
                    "storage": item["storage"],
                    "storageClassName": "cbs",
                    "volumeMode": "Filesystem",
                }

            component_list.append(component)

        params = {
            "k8sClusterName": global_data["k8s_cluster_name"],
            "namespace": namespace,
            "clusterName": global_data["cluster_name"],
            "clusterAlias": global_data["cluster_alias"],
            "storageAddonType": "surrealdb",
            "storageAddonVersion": global_data["major_version"],
            "addonClusterVersion": global_data["major_version"],
            "topoName": topo_name,
            "terminationPolicy": "DoNotTerminate",
            "bkBizId": global_data["bk_biz_id"],
            "bkBizName": global_data["bk_biz_name"],
            "bkAppAbbr": global_data["db_app_abbr"],
            "componentList": component_list,
            "async_to_dbm": False,
            "bk_username": global_data["creator"],
            "tags": [global_data["db_app_abbr"], "dbs"],
            "observeConfig": {
                "bkLogConfig": {"enabled": False},
                "svcMonitor": {"enabled": True, "interval": "60s", "labels": {}},
            },
        }
        KubernetesApi.create_cluster(params)
        trans_data.namespace = namespace
        data.outputs["trans_data"] = trans_data
        return True

    def inputs_format(self) -> List:
        return [
            Service.InputItem(name="kwargs", key="kwargs", type="dict", required=True),
            Service.InputItem(name="global_data", key="global_data", type="dict", required=True),
        ]


class CreateK8sSurrealdbClusterComponent(Component):
    name = __name__
    code = "create_k8s_surrealdb_cluster"
    bound_service = CreateK8sSurrealdbClusterService
