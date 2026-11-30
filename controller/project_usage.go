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

// Hour-aligned half-open ranges match persisted hourly bucket semantics.
func projectUsageRange(c *gin.Context) (int64, int64, bool) {
	end := (common.GetTimestamp()/3600 + 1) * 3600
	start := end - 24*3600
	for _, field := range []struct {
		name   string
		target *int64
	}{{"start_timestamp", &start}, {"end_timestamp", &end}} {
		if raw := c.Query(field.name); raw != "" {
			parsed, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				common.ApiErrorT(c, "Invalid parameters")
				return 0, 0, false
			}
			*field.target = parsed
		}
	}
	if start <= 0 || start%3600 != 0 || end%3600 != 0 || end <= start || end-start > 31*86400 {
		common.ApiErrorT(c, "Use whole-hour ranges of up to 31 days for usage statistics")
		return 0, 0, false
	}
	return start, end, true
}

func GetProjectUsageStatistics(c *gin.Context) {
	start, end, ok := projectUsageRange(c)
	if !ok {
		return
	}
	filter := model.ProjectUsageFilter{Start: start, End: end, GroupBy: c.DefaultQuery("group_by", "project")}
	for _, field := range []struct {
		name   string
		target **int
	}{{"project_id", &filter.ProjectId}, {"department_id", &filter.DepartmentId}, {"supplier_account_id", &filter.SupplierAccountId}} {
		if raw := c.Query(field.name); raw != "" {
			id, err := strconv.Atoi(raw)
			if err != nil || id < 0 {
				common.ApiErrorT(c, "Invalid parameters")
				return
			}
			*field.target = &id
		}
	}
	if raw := c.Param("id"); raw != "" {
		id, err := strconv.Atoi(raw)
		if err != nil || id < 1 {
			common.ApiErrorT(c, "Invalid parameters")
			return
		}
		if _, err := model.GetProjectForUser(c.GetInt("id"), id); err != nil {
			writeProjectAccessDenied(c, id)
			return
		}
		filter.ProjectId = &id
	}
	filter.ModelName = c.Query("model_name")
	page := common.GetPageQuery(c)
	filter.Offset, filter.Limit = page.GetStartIdx(), page.GetPageSize()
	result, err := model.GetProjectUsageStats(c.GetInt("id"), filter)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, result)
}

func ReplayProjectUsage(c *gin.Context) {
	_, root, err := model.ApplyProjectScope(model.DB, c.GetInt("id"))
	if err != nil || !root {
		writeProjectAccessDenied(c, 0)
		return
	}
	start, end, ok := projectUsageRange(c)
	if !ok {
		return
	}
	after := c.Query("after")
	if len(after) > 64 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	queued, next, err := model.ReplayQuotaData(c.Request.Context(), start, end, after)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if err := model.FlushQuotaDataCache(); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "project.usage.replay", map[string]any{"start_timestamp": start, "end_timestamp": end, "queued": queued})
	common.ApiSuccess(c, gin.H{"queued": queued, "next": next})
}
