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

package thirdapi

import (
	"encoding/json"
	"fmt"

	"github.com/pkg/errors"

	"k8s-dbs/common/util"
	infreq "k8s-dbs/infrastructure/request"
	infresp "k8s-dbs/infrastructure/response"
)

// SimpleCheckAllowed 调用 DBM 的 /iam/simple_check_allowed/ 接口做鉴权。
// 完整路径由 dbmIAMBasePath 配置决定（本地: /apis，网关: /api/bkdbm/prod）。
// is_raise_exception=true 时，无权限会返回 code=9900403 + permission 和 apply_url。
// 返回值：
//   - allowed=true, applyData=nil  → 有权限
//   - allowed=false, applyData!=nil → 无权限，附带申请信息
//   - err!=nil → 调用失败
func (d *DbmAPIService) SimpleCheckAllowed(username, actionID string, bkBizID int, resourceID string) (
	bool, *infresp.ApplyData, error,
) {
	url := fmt.Sprintf("http://%s%s/iam/simple_check_allowed/", d.dbmAPIURL, d.dbmIAMBasePath)
	req := infreq.SimpleCheckAllowedRequest{
		ActionID:         actionID,
		BkBizID:          bkBizID,
		ResourceID:       resourceID,
		IsRaiseException: true,
	}

	authHeader, err := json.Marshal(map[string]string{
		"bk_app_code":   d.bkAppCode,
		"bk_app_secret": d.bkAppSecret,
		"bk_username":   username,
	})
	if err != nil {
		return false, nil, errors.Wrap(err, "构建鉴权 Header 失败")
	}
	options := &util.RequestOptions{
		Headers: map[string]string{
			"X-Bkapi-Authorization": string(authHeader),
		},
	}

	resp, err := util.BaseHTTPClient.PostWithResponse(url, req, options)
	if err != nil {
		return false, nil, errors.Wrap(err, "simple_check_allowed HTTP 请求失败")
	}

	var result infresp.SimpleCheckAllowedResponse
	if err := util.BaseHTTPClient.ParseResponse(resp, &result); err != nil {
		return false, nil, errors.Wrap(err, "simple_check_allowed 响应解析失败")
	}

	// 无权限：code=9900403，data 中包含 permission + apply_url
	if result.Code == infresp.PermissionDeniedCode {
		var applyData infresp.ApplyData
		if err := json.Unmarshal(result.Data, &applyData); err != nil {
			return false, nil, errors.Wrap(err, "解析权限申请数据失败")
		}
		return false, &applyData, nil
	}

	// 其他非零 code 视为调用失败
	if result.Code != 0 {
		return false, nil, fmt.Errorf("DBM simple_check_allowed 返回失败(code=%d): %s", result.Code, result.Message)
	}

	// code=0，data=true/false
	var allowed bool
	if err := json.Unmarshal(result.Data, &allowed); err != nil {
		return false, nil, errors.Wrap(err, "解析鉴权结果失败")
	}
	return allowed, nil, nil
}
