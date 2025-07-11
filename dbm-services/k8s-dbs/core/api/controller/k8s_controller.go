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
	commentity "k8s-dbs/common/entity"
	commhelper "k8s-dbs/common/helper"
	"k8s-dbs/core/entity"
	"k8s-dbs/core/provider"
	"k8s-dbs/core/vo/req"
	"k8s-dbs/core/vo/resp"
	"k8s-dbs/errors"
	metarespvo "k8s-dbs/metadata/vo/resp"
	"log/slog"

	"github.com/mitchellh/mapstructure"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

// K8sController k8s 集群管理 controller
type K8sController struct {
	k8sProvider *provider.K8sProvider
}

// CreateNamespace 创建 namespace
func (k *K8sController) CreateNamespace(ctx *gin.Context) {
	var namespaceReq req.K8sNamespaceReqVo
	if err := ctx.ShouldBindJSON(&namespaceReq); err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.CreateK8sNsError, err))
		return
	}
	var namespaceEntity entity.K8sNamespaceEntity
	if err := copier.Copy(&namespaceEntity, &namespaceReq); err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.CreateK8sNsError, err))
		return
	}
	dbsContext := commentity.DbsContext{
		BkAuth: &namespaceReq.BKAuth,
	}
	added, err := k.k8sProvider.CreateNamespace(&dbsContext, &namespaceEntity)
	if err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.CreateK8sNsError, err))
		return
	}
	var data resp.K8sNamespaceRespVo
	if err := copier.Copy(&data, added); err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.CreateK8sNsError, err))
		return
	}
	entity.SuccessResponse(ctx, data, coreconst.Success)
}

// GetPodLogs 获取 pod 日志详情
func (k *K8sController) GetPodLogs(ctx *gin.Context) {
	var logReq req.K8sPodLogReqVo
	if err := ctx.ShouldBindJSON(&logReq); err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetPodLogError, err))
		return
	}
	var podLogEntity entity.K8sPodLogEntity
	if err := copier.Copy(&podLogEntity, &logReq); err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetPodLogError, err))
		return
	}
	logs, _, err := k.k8sProvider.ListPodLogs(&podLogEntity, nil)
	if err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetPodLogError, err))
		return
	}
	data := resp.K8sPodLogRespVo{
		Logs:           logs,
		K8sClusterName: logReq.K8sClusterName,
		ClusterName:    logReq.ClusterName,
		Namespace:      logReq.Namespace,
		PodName:        logReq.PodName,
		Container:      logReq.Container,
	}
	entity.SuccessResponse(ctx, data, coreconst.Success)
}

// ListPodLogs 获取 pod 日志分页结果
func (k *K8sController) ListPodLogs(ctx *gin.Context) {
	slog.Info("### list pod logs")
	pagination, err := commhelper.BuildPagination(ctx)
	if err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetMetaDataErr, err))
		return
	}
	params := commhelper.BuildPageParams(ctx)
	podLogEntity := &entity.K8sPodLogEntity{}
	slog.Info("got params", "params", params)

	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:  &podLogEntity,
		TagName: "json",
	})
	if err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetMetaDataErr, err))
		return
	}
	if err := decoder.Decode(params); err != nil {
		panic(err)
	}
	slog.Info("got podLogEntity", "podLogEntity", podLogEntity)
	logs, count, err := k.k8sProvider.ListPodLogs(podLogEntity, pagination)
	if err != nil {
		entity.ErrorResponse(ctx, errors.NewK8sDbsError(errors.GetPodLogError, err))
		return
	}
	var responseData = metarespvo.PageResult{
		Count:  count,
		Result: logs,
	}
	entity.SuccessResponse(ctx, responseData, coreconst.Success)
}

// NewK8sController 构建 K8sController
func NewK8sController(k8sProvider *provider.K8sProvider) *K8sController {
	return &K8sController{
		k8sProvider,
	}
}
