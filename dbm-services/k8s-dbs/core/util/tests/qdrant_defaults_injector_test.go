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
	"encoding/base64"
	coreconst "k8s-dbs/core/constant"
	coreentity "k8s-dbs/core/entity"
	coreutil "k8s-dbs/core/util"
	"testing"

	"github.com/stretchr/testify/assert"
)

// buildQdrantRequest 构造一个最小 qdrant install 请求，组件名为 "qdrant"。
func buildQdrantRequest(initEnv map[string]interface{}) *coreentity.Request {
	return &coreentity.Request{
		Metadata: coreentity.Metadata{
			StorageAddonType: string(coreconst.Qdrant),
		},
		Spec: coreentity.Spec{
			ComponentList: []coreentity.ComponentResource{
				{ComponentName: "qdrant", Env: initEnv},
			},
		},
	}
}

// assertValidQdrantKey 断言 env 中给定 key 的值是一个合法的 Base64(32B) 密钥。
func assertValidQdrantKey(t *testing.T, env map[string]interface{}, key string) string {
	t.Helper()
	v, ok := env[key]
	assert.True(t, ok, "env 应包含 %s", key)
	s, ok := v.(string)
	assert.True(t, ok, "%s 的值应为 string 类型", key)
	assert.NotEmpty(t, s, "%s 不应为空", key)
	decoded, err := base64.StdEncoding.DecodeString(s)
	assert.NoError(t, err, "%s 应为合法 Base64", key)
	assert.Equal(t, coreconst.QdrantAPIKeyRandBytes, len(decoded),
		"%s 解码后字节数应等于 QdrantAPIKeyRandBytes", key)
	return s
}

// TestQdrantInjector_InjectBothWhenNoneProvided 场景 A：用户未传任何 env → 两个 key 均被自动生成。
func TestQdrantInjector_InjectBothWhenNoneProvided(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	req := buildQdrantRequest(nil)

	err := injector.Inject(req, nil)
	assert.NoError(t, err)

	env := req.Spec.ComponentList[0].Env
	assert.NotNil(t, env)
	k1 := assertValidQdrantKey(t, env, coreconst.QdrantEnvAPIKey)
	k2 := assertValidQdrantKey(t, env, coreconst.QdrantEnvReadOnlyAPIKey)
	assert.NotEqual(t, k1, k2, "读写 key 与只读 key 不应相同")
}

// TestQdrantInjector_PreserveUserProvided 场景 B：用户传入其一 → 保留用户值，另一个被生成。
func TestQdrantInjector_PreserveUserProvided(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	userKey := "user-provided-api-key"
	req := buildQdrantRequest(map[string]interface{}{
		coreconst.QdrantEnvAPIKey: userKey,
	})

	err := injector.Inject(req, nil)
	assert.NoError(t, err)

	env := req.Spec.ComponentList[0].Env
	assert.Equal(t, userKey, env[coreconst.QdrantEnvAPIKey], "用户传入值应原样保留")
	// 只读 key 应自动生成（合法 Base64 32B）
	assertValidQdrantKey(t, env, coreconst.QdrantEnvReadOnlyAPIKey)
}

// TestQdrantInjector_ReuseFromExistingEnv 场景 C：传入 existingEnvByComp 且用户未传 → 复用既有值。
func TestQdrantInjector_ReuseFromExistingEnv(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	existingAPIKey := "existing-api-key-from-cluster-cr"
	existingReadOnlyKey := "existing-read-only-key"
	existingEnvByComp := map[string]map[string]interface{}{
		"qdrant": {
			coreconst.QdrantEnvAPIKey:         existingAPIKey,
			coreconst.QdrantEnvReadOnlyAPIKey: existingReadOnlyKey,
		},
	}
	req := buildQdrantRequest(nil)

	err := injector.Inject(req, existingEnvByComp)
	assert.NoError(t, err)

	env := req.Spec.ComponentList[0].Env
	assert.Equal(t, existingAPIKey, env[coreconst.QdrantEnvAPIKey], "应复用既有读写 key")
	assert.Equal(t, existingReadOnlyKey, env[coreconst.QdrantEnvReadOnlyAPIKey], "应复用既有只读 key")
}

// TestQdrantInjector_PriorityUserGtExistingGtGenerated 场景 D：三者同时存在时优先级。
func TestQdrantInjector_PriorityUserGtExistingGtGenerated(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	userAPIKey := "user-wins"
	existingReadOnlyKey := "existing-ro-wins-over-generated"

	req := buildQdrantRequest(map[string]interface{}{
		// 只传读写 key，让只读 key 走 existing
		coreconst.QdrantEnvAPIKey: userAPIKey,
	})
	existingEnvByComp := map[string]map[string]interface{}{
		"qdrant": {
			// 既有读写 key 不应覆盖用户传入值
			coreconst.QdrantEnvAPIKey:         "existing-should-be-ignored",
			coreconst.QdrantEnvReadOnlyAPIKey: existingReadOnlyKey,
		},
	}

	err := injector.Inject(req, existingEnvByComp)
	assert.NoError(t, err)

	env := req.Spec.ComponentList[0].Env
	assert.Equal(t, userAPIKey, env[coreconst.QdrantEnvAPIKey], "用户传入值优先级最高")
	assert.Equal(t, existingReadOnlyKey, env[coreconst.QdrantEnvReadOnlyAPIKey], "existing 优先于新生成")
}

// TestQdrantInjector_NilEnvInitialized env 为 nil 时应被初始化。
func TestQdrantInjector_NilEnvInitialized(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	req := &coreentity.Request{
		Spec: coreentity.Spec{
			ComponentList: []coreentity.ComponentResource{
				{ComponentName: "qdrant"}, // Env == nil
			},
		},
	}
	err := injector.Inject(req, nil)
	assert.NoError(t, err)
	assert.NotNil(t, req.Spec.ComponentList[0].Env)
	assertValidQdrantKey(t, req.Spec.ComponentList[0].Env, coreconst.QdrantEnvAPIKey)
	assertValidQdrantKey(t, req.Spec.ComponentList[0].Env, coreconst.QdrantEnvReadOnlyAPIKey)
}

// TestQdrantInjector_EmptyStringTreatedAsAbsent env 中已有空字符串应被视为缺省并生成新值。
func TestQdrantInjector_EmptyStringTreatedAsAbsent(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	req := buildQdrantRequest(map[string]interface{}{
		coreconst.QdrantEnvAPIKey: "",
	})
	err := injector.Inject(req, nil)
	assert.NoError(t, err)
	assertValidQdrantKey(t, req.Spec.ComponentList[0].Env, coreconst.QdrantEnvAPIKey)
}

// TestQdrantInjector_NilRequest 入参 request 为 nil 时不 panic。
func TestQdrantInjector_NilRequest(t *testing.T) {
	injector := &coreutil.QdrantDefaultsInjector{}
	err := injector.Inject(nil, nil)
	assert.NoError(t, err)
}
