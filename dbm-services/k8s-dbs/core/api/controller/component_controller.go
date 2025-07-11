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

package controller

import (
	coreconst "k8s-dbs/common/constant"
	commhelper "k8s-dbs/common/helper"
	coreentity "k8s-dbs/core/entity"
	"k8s-dbs/core/provider"
	respvo "k8s-dbs/core/vo/resp"
	"k8s-dbs/errors"
	metarespvo "k8s-dbs/metadata/vo/resp"

	"github.com/mitchellh/mapstructure"

	"github.com/jinzhu/copier"

	"github.com/gin-gonic/gin"
)

// ComponentController 存储集群管理 Controller
type ComponentController struct {
	componentProvider *provider.ComponentProvider
}

// NewComponentController 创建 ClusterController 实例
func NewComponentController(componentProvider *provider.ComponentProvider) *ComponentController {
	return &ComponentController{
		componentProvider,
	}
}

// DescribeComponent 查看组件详情
func (c *ComponentController) DescribeComponent(ctx *gin.Context) {
	request := &coreentity.Request{}
	err := ctx.BindJSON(&request)
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.DescribeComponentError, err))
		return
	}
	responseData, err := c.componentProvider.DescribeComponent(request)
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.DescribeComponentError, err))
		return
	}
	coreentity.SuccessResponse(ctx, responseData, coreconst.Success)
}

// ListPods 查看组件实例列表
func (c *ComponentController) ListPods(ctx *gin.Context) {
	pagination, err := commhelper.BuildPagination(ctx)
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.DescribeComponentError, err))
		return
	}
	params := commhelper.BuildPageParams(ctx)
	componentParams := &coreentity.ComponentQueryParams{}
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:  &componentParams,
		TagName: "json",
	})
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetMetaDataErr, err))
		return
	}
	if err := decoder.Decode(params); err != nil {
		panic(err)
	}
	pods, count, err := c.componentProvider.ListPods(componentParams, pagination)
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.DescribeComponentError, err))
		return
	}
	var responseData = metarespvo.PageResult{
		Count:  count,
		Result: pods,
	}
	coreentity.SuccessResponse(ctx, responseData, coreconst.Success)
}

// GetComponentLinks 获取组件链接信息
func (c *ComponentController) GetComponentLinks(ctx *gin.Context) {
	params := commhelper.BuildPageParams(ctx)
	var svcEntity coreentity.K8sSvcEntity
	if err := copier.Copy(&svcEntity, params); err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetClusterSvcError, err))
		return
	}
	internalServices, err := c.componentProvider.GetComponentInternalSvc(&svcEntity)
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetComponentSvcError, err))
		return
	}
	externalServices, err := c.componentProvider.GetComponentExternalSvc(&svcEntity)
	if err != nil {
		coreentity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetComponentSvcError, err))
		return
	}
	data := respvo.K8sComponentSvcRespVo{
		K8sClusterName:      svcEntity.K8sClusterName,
		ClusterName:         svcEntity.ClusterName,
		Namespace:           svcEntity.Namespace,
		ComponentName:       svcEntity.ComponentName,
		InternalServiceInfo: internalServices,
		ExternalServiceInfo: externalServices,
	}
	coreentity.SuccessResponse(ctx, data, coreconst.Success)
}
