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

package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"k8s-dbs/common/constant"
	infresp "k8s-dbs/infrastructure/response"
)

// mockIAMChecker 实现 iamChecker 接口，供测试注入
type mockIAMChecker struct {
	allowed   bool
	applyData *infresp.ApplyData
	err       error
}

func (m *mockIAMChecker) SimpleCheckAllowed(_, _ string, _ int, _ string) (bool, *infresp.ApplyData, error) {
	return m.allowed, m.applyData, m.err
}

// --- checkIAMPermission unit tests ---

func TestCheckIAMPermission_APINotInMapping(t *testing.T) {
	checker := &mockIAMChecker{allowed: false}
	reqMap := map[string]interface{}{"cluster_type": "k8s_surreal"}

	allowed, applyData, err := checkIAMPermission(checker, "unknown_api", reqMap, "user1")

	assert.NoError(t, err)
	assert.True(t, allowed)
	assert.Nil(t, applyData)
}

func TestCheckIAMPermission_AdminOnlyAction(t *testing.T) {
	checker := &mockIAMChecker{}
	reqMap := map[string]interface{}{"cluster_type": "k8s_surreal"}

	allowed, _, err := checkIAMPermission(checker, constant.APIMetaAddonCategoryCreate, reqMap, "user1")

	assert.NoError(t, err)
	assert.False(t, allowed)
}

func TestCheckIAMPermission_UnknownClusterType(t *testing.T) {
	checker := &mockIAMChecker{}
	reqMap := map[string]interface{}{"cluster_type": "unknown_type"}

	allowed, _, err := checkIAMPermission(checker, constant.APIClusterDelete, reqMap, "user1")

	assert.Error(t, err)
	assert.False(t, allowed)
	assert.Contains(t, err.Error(), "未知的集群类型")
}

func TestCheckIAMPermission_CreateCluster_Allowed(t *testing.T) {
	checker := &mockIAMChecker{allowed: true}
	reqMap := map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"bkBizId":      float64(123),
	}

	allowed, applyData, err := checkIAMPermission(checker, constant.APIClusterCreate, reqMap, "user1")

	assert.NoError(t, err)
	assert.True(t, allowed)
	assert.Nil(t, applyData)
}

func TestCheckIAMPermission_CreateCluster_MissingBkBizId_Error(t *testing.T) {
	checker := &mockIAMChecker{allowed: true}
	reqMap := map[string]interface{}{
		"cluster_type": "k8s_surreal",
	}

	allowed, _, err := checkIAMPermission(checker, constant.APIClusterCreate, reqMap, "user1")

	assert.Error(t, err)
	assert.False(t, allowed)
	assert.Contains(t, err.Error(), "bkBizId")
}

func TestCheckIAMPermission_CreateCluster_ZeroBkBizId_Error(t *testing.T) {
	checker := &mockIAMChecker{allowed: true}
	reqMap := map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"bkBizId":      float64(0),
	}

	allowed, _, err := checkIAMPermission(checker, constant.APIClusterCreate, reqMap, "user1")

	assert.Error(t, err)
	assert.False(t, allowed)
}

func TestCheckIAMPermission_DeleteCluster_NotAllowed_WithApplyData(t *testing.T) {
	expectedData := &infresp.ApplyData{
		Permission: infresp.PermissionData{
			SystemID:   "bk_dbm",
			SystemName: "数据库管理",
			Actions: []infresp.PermissionAction{
				{ID: "k8s_surreal_destroy", Name: "K8s SurrealDB 下架"},
			},
		},
		ApplyURL: "https://iam.example.com/apply",
	}
	checker := &mockIAMChecker{allowed: false, applyData: expectedData}
	reqMap := map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"clusterName":  "cluster-1",
	}

	allowed, applyData, err := checkIAMPermission(checker, constant.APIClusterDelete, reqMap, "user1")

	assert.NoError(t, err)
	assert.False(t, allowed)
	assert.NotNil(t, applyData)
	assert.Equal(t, expectedData.ApplyURL, applyData.ApplyURL)
	assert.Equal(t, "bk_dbm", applyData.Permission.SystemID)
}

func TestCheckIAMPermission_DBMError(t *testing.T) {
	checker := &mockIAMChecker{err: fmt.Errorf("DBM unavailable")}
	reqMap := map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"clusterName":  "cluster-1",
	}

	_, _, err := checkIAMPermission(checker, constant.APIClusterDelete, reqMap, "user1")

	assert.Error(t, err)
}

// --- APIAuthMiddleware integration tests ---

func setupRouter(checker iamChecker) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(apiAuthMiddlewareWithChecker(checker))
	r.GET("/v4/dbs/cluster/desc", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"result": true})
	})
	r.POST("/v4/dbs/cluster/create", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"result": true, "data": "created"})
	})
	r.POST("/v4/dbs/cluster/delete", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"result": true, "data": "deleted"})
	})
	r.POST("/unknown/path", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"result": true})
	})
	return r
}

func TestAPIAuthMiddleware_GETRequest_Passthrough(t *testing.T) {
	r := setupRouter(&mockIAMChecker{allowed: false})
	req := httptest.NewRequest(http.MethodGet, "/v4/dbs/cluster/desc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAPIAuthMiddleware_UnregisteredPath_Passthrough(t *testing.T) {
	r := setupRouter(&mockIAMChecker{allowed: false})
	w := testPostJSON(r, "/unknown/path", map[string]interface{}{"bk_username": "user1"})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAPIAuthMiddleware_EmptyBody_Error(t *testing.T) {
	r := setupRouter(&mockIAMChecker{allowed: true})
	req := httptest.NewRequest(http.MethodPost, "/v4/dbs/cluster/create", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.False(t, resp["result"].(bool))
}

func TestAPIAuthMiddleware_NoBKUsername_InternalCall_Passthrough(t *testing.T) {
	r := setupRouter(&mockIAMChecker{allowed: false})
	w := testPostJSON(r, "/v4/dbs/cluster/create", map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"bkBizId":      123,
	})
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["result"].(bool))
}

func TestAPIAuthMiddleware_EmptyBKUsername_InternalCall_Passthrough(t *testing.T) {
	r := setupRouter(&mockIAMChecker{allowed: false})
	w := testPostJSON(r, "/v4/dbs/cluster/create", map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"bk_username":  "",
		"bkBizId":      123,
	})
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["result"].(bool))
}

func TestAPIAuthMiddleware_UserAllowed_Passthrough(t *testing.T) {
	r := setupRouter(&mockIAMChecker{allowed: true})
	w := testPostJSON(r, "/v4/dbs/cluster/delete", map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"clusterName":  "cluster-1",
		"bk_username":  "user1",
	})
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp["result"].(bool))
	assert.Equal(t, "deleted", resp["data"])
}

func TestAPIAuthMiddleware_UserNotAllowed_PermissionDenied(t *testing.T) {
	applyData := &infresp.ApplyData{
		Permission: infresp.PermissionData{
			SystemID:   "bk_dbm",
			SystemName: "数据库管理",
			Actions: []infresp.PermissionAction{
				{ID: "k8s_surreal_destroy", Name: "K8s SurrealDB 下架"},
			},
		},
		ApplyURL: "https://iam.example.com/apply",
	}
	r := setupRouter(&mockIAMChecker{allowed: false, applyData: applyData})
	w := testPostJSON(r, "/v4/dbs/cluster/delete", map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"clusterName":  "cluster-1",
		"bk_username":  "user1",
	})
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.False(t, resp["result"].(bool))

	data, ok := resp["data"].(map[string]interface{})
	require.True(t, ok, "data 字段应为对象")
	assert.NotEmpty(t, data["apply_url"], "应包含申请链接")
	perm, ok := data["permission"].(map[string]interface{})
	require.True(t, ok, "应包含 permission 字段")
	assert.Equal(t, "bk_dbm", perm["system_id"])
}

func TestAPIAuthMiddleware_IAMError_ThirdAPIError(t *testing.T) {
	r := setupRouter(&mockIAMChecker{err: fmt.Errorf("IAM unreachable")})
	w := testPostJSON(r, "/v4/dbs/cluster/delete", map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"clusterName":  "cluster-1",
		"bk_username":  "user1",
	})
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.False(t, resp["result"].(bool))
}

func TestAPIAuthMiddleware_UserNotAllowed_NilApplyData(t *testing.T) {
	// 测试 allowed=false, applyData=nil 路径（如 AdminOnlyAction）
	r := setupRouter(&mockIAMChecker{allowed: false, applyData: nil})
	w := testPostJSON(r, "/v4/dbs/cluster/delete", map[string]interface{}{
		"cluster_type": "k8s_surreal",
		"clusterName":  "cluster-1",
		"bk_username":  "user1",
	})
	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.False(t, resp["result"].(bool))
	assert.Nil(t, resp["data"], "applyData 为 nil 时 data 字段应为 null")
}
