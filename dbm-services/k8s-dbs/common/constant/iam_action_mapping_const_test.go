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

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAPIToIAMAction_AllWriteAPIsHaveMapping 验证所有写操作 API 都在 APIToIAMAction 映射中
func TestAPIToIAMAction_AllWriteAPIsHaveMapping(t *testing.T) {
	// 以下是已知需要鉴权的写操作 API，验证均有映射
	writeAPIs := []string{
		APIClusterCreate,
		APIClusterDelete,
		APIClusterUpdate,
		APIClusterPartialUpdate,
		APIClusterExpose,
		APIClusterServiceInfo,
		APIClusterStart,
		APIClusterStop,
		APIClusterRestart,
		APIClusterVScaling,
		APIClusterHScaling,
		APIClusterVExpansion,
		APIClusterUpgrade,
		APIAddonInstall,
		APIAddonUninstall,
		APIAddonUpgrade,
		APIK8sNsCreate,
		APIK8sPodDelete,
		APIMetaAddonCategoryCreate,
	}

	for _, api := range writeAPIs {
		_, exists := APIToIAMAction[api]
		assert.True(t, exists, "API %s should have IAM action mapping", api)
	}
}

// TestClusterTypeToIAMPrefix_AllSixTypes 验证 6 个集群类型都有前缀映射
func TestClusterTypeToIAMPrefix_AllSixTypes(t *testing.T) {
	expectedTypes := []string{
		"k8s_surreal",
		"k8s_vm",
		"k8s_rw",
		"k8s_mv",
		"k8s_qdrant",
		"k8s_greptimedb",
	}

	for _, ct := range expectedTypes {
		prefix, exists := ClusterTypeToIAMPrefix[ct]
		assert.True(t, exists, "cluster type %s should have IAM prefix mapping", ct)
		assert.NotEmpty(t, prefix, "IAM prefix for cluster type %s should not be empty", ct)
	}
}

// TestAPIToIAMAction_ActionIDFormat 验证替换后的 action_id 不含 {type} 占位符
func TestAPIToIAMAction_ActionIDFormat(t *testing.T) {
	for apiName, template := range APIToIAMAction {
		if template == AdminOnlyAction {
			continue
		}
		for clusterType, prefix := range ClusterTypeToIAMPrefix {
			actionID := strings.Replace(template, "{type}", prefix, 1)
			assert.NotContains(t, actionID, "{type}",
				"after replacing, action_id should not contain {type}: api=%s, cluster=%s, result=%s",
				apiName, clusterType, actionID)
			assert.NotEmpty(t, actionID,
				"action_id should not be empty: api=%s, cluster=%s", apiName, clusterType)
		}
	}
}

// TestAdminOnlyAction_IsCorrectValue 验证 AdminOnlyAction 常量值
func TestAdminOnlyAction_IsCorrectValue(t *testing.T) {
	assert.Equal(t, "_admin_only", AdminOnlyAction)
	assert.Equal(t, AdminOnlyAction, APIToIAMAction[APIMetaAddonCategoryCreate])
}
