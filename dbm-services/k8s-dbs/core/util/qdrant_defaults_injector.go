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

package util

import (
	coreconst "k8s-dbs/core/constant"
	coreentity "k8s-dbs/core/entity"
	"log/slog"
)

// QdrantDefaultsInjector Qdrant 启动前默认值注入策略。
//
// 功能：在 install Qdrant 集群时，为每个组件按需补齐两个鉴权环境变量：
//   - QDRANT__SERVICE__API_KEY         （读写 API Key）
//   - QDRANT__SERVICE__READ_ONLY_API_KEY（只读 API Key）
//
// 优先级：用户显式传入值 > existingEnv 既有值（幂等复用）> 新生成（crypto/rand base64 32B）。
type QdrantDefaultsInjector struct{}

// Inject 实现 AddonDefaultsInjector 接口。
func (q *QdrantDefaultsInjector) Inject(
	request *coreentity.Request,
	existingEnvByComp map[string]map[string]interface{},
) error {
	if request == nil {
		return nil
	}
	for i := range request.ComponentList {
		comp := &request.ComponentList[i]
		if comp.Env == nil {
			comp.Env = make(map[string]interface{})
		}
		if err := q.ensureEnv(comp, existingEnvByComp, coreconst.QdrantEnvAPIKey); err != nil {
			return err
		}
		if err := q.ensureEnv(comp, existingEnvByComp, coreconst.QdrantEnvReadOnlyAPIKey); err != nil {
			return err
		}
	}
	return nil
}

// ensureEnv 按"用户传入值 > existingEnv 既有值 > 新生成"的优先级，为单个 env key 补齐值。
// 已存在用户传入值时直接返回；未传入但 existingEnv 有则复用；两者皆无才生成新值。
func (q *QdrantDefaultsInjector) ensureEnv(
	comp *coreentity.ComponentResource,
	existingEnvByComp map[string]map[string]interface{},
	envKey string,
) error {
	// 1. 用户传入值优先级最高（非 nil 且非空字符串视为用户显式传入）
	if v, ok := comp.Env[envKey]; ok && !isEmptyEnvValue(v) {
		return nil
	}
	// 2. existingEnv 复用（幂等）
	if existingEnvByComp != nil {
		if envMap, ok := existingEnvByComp[comp.ComponentName]; ok && envMap != nil {
			if v, ok := envMap[envKey]; ok && !isEmptyEnvValue(v) {
				comp.Env[envKey] = v
				return nil
			}
		}
	}
	// 3. 新生成
	key, err := GenerateBase64RandKey(coreconst.QdrantAPIKeyRandBytes)
	if err != nil {
		return err
	}
	comp.Env[envKey] = key
	// 仅记录组件名与 key 名，不记录密钥明文
	slog.Info("qdrant defaults injector: generated env",
		"component", comp.ComponentName, "envKey", envKey)
	return nil
}

// isEmptyEnvValue 判断 env map 中的 value 是否为"空"（nil 或空字符串）。
// 非字符串类型（例如 bool/int）一律视为非空。
func isEmptyEnvValue(v interface{}) bool {
	if v == nil {
		return true
	}
	if s, ok := v.(string); ok {
		return s == ""
	}
	return false
}

// init 将 QdrantDefaultsInjector 注册到全局工厂 DefaultsFactory。
func init() {
	DefaultsFactory.InjectorMap[coreconst.Qdrant] = &QdrantDefaultsInjector{}
}
