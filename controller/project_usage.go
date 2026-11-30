package controller

import (
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

// Explicit safe projection excludes bodies, IPs and privileged diagnostics.
type projectUsageRow struct {
	Id int `json:"id"`
	types.RequestAttribution
	CreatedAt         int64  `json:"created_at"`
	Type              int    `json:"type"`
	ModelName         string `json:"model_name"`
	TokenId           int    `json:"token_id"`
	TokenName         string `json:"token_name"`
	ChannelId         int    `json:"channel_id"`
	PromptTokens      int    `json:"prompt_tokens"`
	CompletionTokens  int    `json:"completion_tokens"`
	IsStream          bool   `json:"is_stream"`
	UsageSource       string `json:"usage_source"`
	RequestId         string `json:"request_id"`
	UpstreamRequestId string `json:"upstream_request_id"`
}

func GetProjectUsage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if _, err := model.GetProjectForUser(c.GetInt("id"), id); err != nil {
		writeProjectAccessDenied(c, id)
		return
	}
	page := common.GetPageQuery(c)
	filter := logFilterFromQuery(c, false)
	filter.ProjectId = id
	start, err := limitLogTimeRange(filter.StartTimestamp, filter.EndTimestamp)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	filter.StartTimestamp = start
	logs, total, err := model.GetAllLogs(filter, page.GetStartIdx(), page.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	rows := make([]projectUsageRow, 0, len(logs))
	for _, log := range logs {
		rows = append(rows, projectUsageRow{Id: log.Id, RequestAttribution: log.RequestAttribution, CreatedAt: log.CreatedAt, Type: log.Type, ModelName: log.ModelName, TokenId: log.TokenId, TokenName: log.TokenName, ChannelId: log.ChannelId, PromptTokens: log.PromptTokens, CompletionTokens: log.CompletionTokens, IsStream: log.IsStream, UsageSource: log.UsageSource, RequestId: log.RequestId, UpstreamRequestId: log.UpstreamRequestId})
	}
	page.SetTotal(int(total))
	page.SetItems(rows)
	common.ApiSuccess(c, page)
}

func RotateToken(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if _, err := model.GetTokenByIds(id, c.GetInt("id")); err != nil {
		common.ApiError(c, err)
		return
	}
	payload, err := common.Marshal(map[string]int{"token_id": id})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	proof := middleware.RequireSecurityProof(c, service.VerificationOperation{Scope: service.VerificationScopeAPITokenRotate, Context: payload})
	if proof == nil {
		return
	}
	if err := model.RotateProjectToken(c.GetInt("id"), id); err != nil {
		common.ApiError(c, err)
		return
	}
	tokenAuditParams(c)["id"] = id
	tokenAuditParams(c)["verification_method"] = proof.Method
	common.SetContextKey(c, constant.ContextKeyTokenAuditSucceeded, true)
	common.ApiSuccess(c, nil)
}
