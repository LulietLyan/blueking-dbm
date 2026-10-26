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
)

// AddonDefaultsInjector 定义 addon 启动前的默认值注入策略接口（策略模式）。
//
// 该接口用于在 helm install 之前，为特定 addon 的组件按需补齐默认 env 等运行参数。
// 不同 addon 的注入逻辑由各自的具体实现承担（如 QdrantDefaultsInjector），
// 主调用方（cluster_provider / kb_util）通过 AddonDefaultsFactory 按 StorageAddonType 分发，
// 保证主流程与具体 addon 解耦。
//
// 参数：
//   - request: 本次 install 的请求对象，策略实现应就地回填 request.ComponentList[*].Env。
//   - existingEnvByComp: 若该 release/cluster 已存在，则传入其既有的 env 快照
//     （map[componentName]map[envName]envValue），用于幂等复用；首次创建时可为 nil 或空 map。
type AddonDefaultsInjector interface {
	Inject(request *coreentity.Request, existingEnvByComp map[string]map[string]interface{}) error
}

// NoopDefaultsInjector 空实现，所有未注册的 addon 走这里，保证主流程无需空指针判断。
type NoopDefaultsInjector struct{}

// Inject 不执行任何操作，直接返回 nil。
func (n *NoopDefaultsInjector) Inject(_ *coreentity.Request, _ map[string]map[string]interface{}) error {
	return nil
}

// AddonDefaultsFactory addon 默认值注入器工厂（工厂模式）。
// 以 StorageAddonType 为键维护注入器注册表，查找未命中时统一返回 NoopDefaultsInjector。
type AddonDefaultsFactory struct {
	InjectorMap map[coreconst.StorageAddonType]AddonDefaultsInjector
}

// GetInjector 根据 StorageAddonType 返回对应的 AddonDefaultsInjector。
// 若该类型未注册，则返回 &NoopDefaultsInjector{}。
func (f *AddonDefaultsFactory) GetInjector(addonType coreconst.StorageAddonType) AddonDefaultsInjector {
	if injector, ok := f.InjectorMap[addonType]; ok {
		return injector
	}
	return &NoopDefaultsInjector{}
}

// DefaultsFactory 全局 AddonDefaultsFactory 单例。
// 具体 Injector 由各实现文件在自己的 init() 中注册到 DefaultsFactory.InjectorMap。
var DefaultsFactory = &AddonDefaultsFactory{}

func init() {
	DefaultsFactory.InjectorMap = make(map[coreconst.StorageAddonType]AddonDefaultsInjector)
}
