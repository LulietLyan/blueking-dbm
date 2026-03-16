/*
TencentBlueKing is pleased to support the open source community by making
蓝鲸智云-DB管理系统(BlueKing-BK-DBM) available.

Copyright (C) 2017-2023 THL A29 Limited, a Tencent company. All rights reserved.

Licensed under the MIT License (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at
https://opensource.org/licenses/MIT

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package constant

// AdminOnlyAction 表示该接口仅限管理员，不做 IAM 细粒度鉴权
const AdminOnlyAction = "_admin_only"

// APIToIAMAction 将 API 名称常量映射到 IAM action_id 模板
// {type} 占位符在运行时替换为 ClusterTypeToIAMPrefix 中的值
// 替换后得到完整 action_id，如 k8s_surreal_apply
var APIToIAMAction = map[string]string{
	APIClusterCreate:           "{type}_apply",
	APIClusterDelete:           "{type}_destroy",
	APIClusterUpdate:           "{type}_edit",
	APIClusterPartialUpdate:    "{type}_edit",
	APIClusterExpose:           "{type}_edit",
	APIClusterServiceInfo:      "{type}_edit",
	APIClusterStart:            "{type}_enable_disable",
	APIClusterStop:             "{type}_enable_disable",
	APIClusterRestart:          "{type}_enable_disable",
	APIClusterVScaling:         "{type}_scale",
	APIClusterHScaling:         "{type}_scale",
	APIClusterVExpansion:       "{type}_scale",
	APIClusterUpgrade:          "{type}_upgrade",
	APIAddonInstall:            "{type}_addon_manage",
	APIAddonUninstall:          "{type}_addon_manage",
	APIAddonUpgrade:            "{type}_addon_manage",
	APIK8sNsCreate:             "{type}_edit",
	APIK8sPodDelete:            "{type}_edit",
	APIMetaAddonCategoryCreate: AdminOnlyAction,
}

// ClusterTypeToIAMPrefix 映射 cluster_type 请求字段到 IAM action 前缀
// 替换 {type} 后得到完整 action_id，如 k8s_surreal_apply
var ClusterTypeToIAMPrefix = map[string]string{
	"k8s_surreal":    "k8s_surreal",
	"k8s_vm":         "k8s_vm",
	"k8s_rw":         "k8s_rw",
	"k8s_mv":         "k8s_mv",
	"k8s_qdrant":     "k8s_qdrant",
	"k8s_greptimedb": "k8s_greptimedb",
}
