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

package tests

import (
	coreconst "k8s-dbs/core/constant"
	coreentity "k8s-dbs/core/entity"
	coreutil "k8s-dbs/core/util"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDefaultsFactory_GetInjector_Qdrant 已注册 Qdrant 应返回 *QdrantDefaultsInjector。
func TestDefaultsFactory_GetInjector_Qdrant(t *testing.T) {
	injector := coreutil.DefaultsFactory.GetInjector(coreconst.Qdrant)
	assert.NotNil(t, injector)
	_, ok := injector.(*coreutil.QdrantDefaultsInjector)
	assert.True(t, ok, "Qdrant 应返回 *QdrantDefaultsInjector 类型")
}

// TestDefaultsFactory_GetInjector_Unregistered 未注册 addon 应返回 *NoopDefaultsInjector。
func TestDefaultsFactory_GetInjector_Unregistered(t *testing.T) {
	// Surreal 当前未注册 injector，应兜底 Noop
	injector := coreutil.DefaultsFactory.GetInjector(coreconst.Surreal)
	assert.NotNil(t, injector)
	_, ok := injector.(*coreutil.NoopDefaultsInjector)
	assert.True(t, ok, "未注册 addon 应返回 *NoopDefaultsInjector 类型")
}

// TestNoopDefaultsInjector_Inject Noop 不修改 request 且不报错。
func TestNoopDefaultsInjector_Inject(t *testing.T) {
	injector := &coreutil.NoopDefaultsInjector{}

	req := &coreentity.Request{
		Spec: coreentity.Spec{
			ComponentList: []coreentity.ComponentResource{
				{ComponentName: "foo", Env: map[string]interface{}{"KEEP": "me"}},
			},
		},
	}
	err := injector.Inject(req, nil)
	assert.NoError(t, err)
	assert.Equal(t, "me", req.Spec.ComponentList[0].Env["KEEP"])
	assert.Len(t, req.Spec.ComponentList[0].Env, 1, "Noop 不得新增 env")
}
