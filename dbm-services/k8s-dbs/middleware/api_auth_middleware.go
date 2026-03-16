package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"k8s-dbs/common/api"
	"k8s-dbs/common/constant"
	"k8s-dbs/common/util"
	apierrors "k8s-dbs/errors"
	infresp "k8s-dbs/infrastructure/response"
	"k8s-dbs/infrastructure/thirdapi"
)

// iamChecker 抽象 IAM 鉴权操作，方便测试注入 mock
type iamChecker interface {
	// SimpleCheckAllowed 调用 DBM simple_check_allowed 做鉴权
	// 返回：allowed, applyData（无权限时非 nil）, err
	SimpleCheckAllowed(username, actionID string, bkBizID int, resourceID string) (bool, *infresp.ApplyData, error)
}

// APIAuthMiddleware API 权限校验中间件（调用 DBM IAM 接口做细粒度鉴权）
func APIAuthMiddleware() gin.HandlerFunc {
	return apiAuthMiddlewareWithChecker(thirdapi.GetDbmAPIService())
}

// apiAuthMiddlewareWithChecker 接受接口，供测试注入 mock
func apiAuthMiddlewareWithChecker(checker iamChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		method := c.Request.Method
		apiName := constant.GetAPIName(path)

		if apiName == "" || method == http.MethodGet {
			c.Next()
			return
		}

		reqBody := ParseReqBody(c)
		if len(reqBody) == 0 {
			api.ErrorResponse(c, apierrors.NewK8sDbsError(
				apierrors.ParameterInvalidError, fmt.Errorf("request body不能为空")))
			c.Abort()
			return
		}

		reqMap, err := util.JSONStrToMap(string(reqBody))
		if err != nil {
			slog.Warn("failed to parse request body", "error", err)
			api.ErrorResponse(c, apierrors.NewK8sDbsError(
				apierrors.ParameterInvalidError, fmt.Errorf("request body格式错误")))
			c.Abort()
			return
		}

		userName, _ := reqMap["bk_username"].(string)
		if userName == "" {
			// bk_username 为空说明是系统内部调用，跳过用户级鉴权
			c.Next()
			return
		}

		allowed, applyData, authErr := checkIAMPermission(checker, apiName, reqMap, userName)
		if authErr != nil {
			slog.Error("IAM 鉴权失败", "error", authErr, "user", userName, "api", apiName)
			api.ErrorResponse(c, apierrors.NewK8sDbsError(apierrors.ThirdAPIError, authErr))
			c.Abort()
			return
		}
		if !allowed {
			api.PermissionDeniedResponse(c, applyData)
			c.Abort()
			return
		}
		c.Next()
	}
}

// checkIAMPermission 调用 DBM SaaS 的 simple_check_allowed 做鉴权。
// DBM 负责实际的 IAM 查询和审计日志记录，k8s-dbs 只传递用户身份和操作上下文。
func checkIAMPermission(checker iamChecker, apiName string, reqMap map[string]interface{}, userName string) (
	allowed bool, applyData *infresp.ApplyData, err error,
) {
	actionTemplate, exists := constant.APIToIAMAction[apiName]
	if !exists {
		return true, nil, nil
	}
	if actionTemplate == constant.AdminOnlyAction {
		return false, nil, nil // 仅限管理员，视为无权限（非第三方调用错误）
	}

	clusterType, _ := reqMap["cluster_type"].(string)
	iamPrefix, ok := constant.ClusterTypeToIAMPrefix[clusterType]
	if !ok {
		return false, nil, fmt.Errorf("未知的集群类型: %s", clusterType)
	}

	actionID := strings.Replace(actionTemplate, "{type}", iamPrefix, 1)

	var bkBizID int
	var resourceID string
	if apiName == constant.APIClusterCreate {
		bizIDFloat, ok := reqMap["bkBizId"].(float64)
		if !ok || bizIDFloat <= 0 {
			return false, nil, fmt.Errorf("bkBizId 缺失或无效")
		}
		bkBizID = int(bizIDFloat)
		resourceID = ""
	} else {
		clusterName, _ := reqMap["clusterName"].(string)
		if clusterName == "" {
			return false, nil, fmt.Errorf("clusterName 缺失或无效")
		}
		resourceID = clusterName
		// 非创建操作，bk_biz_id 可选
		if bizIDFloat, ok := reqMap["bkBizId"].(float64); ok {
			bkBizID = int(bizIDFloat)
		}
	}

	return checker.SimpleCheckAllowed(userName, actionID, bkBizID, resourceID)
}
