package model

import (
	"context"
	"database/sql"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// QuotaDataEvent is a durable delivery ledger. Keep applied IDs so replaying
// retained logs cannot charge a bucket twice. Payload contains usage facts only.
type QuotaDataEvent struct {
	EventID           string `json:"-" gorm:"primaryKey;size:64;comment:唯一聚合事件标识，重复投递不重复累计"`
	ProjectId         int    `gorm:"not null;default:0;index;comment:事件发生时的项目ID，0未归属"`
	DepartmentId      int    `gorm:"not null;default:0;index;comment:事件发生时的费用承担部门ID"`
	SupplierAccountId int    `gorm:"not null;default:0;index;comment:事件发生时的采购账户ID"`
	ModelName         string `gorm:"size:64;not null;default:'';comment:原模型统计名称"`
	CreatedAt         int64  `gorm:"not null;index;comment:消费记录时间戳"`
	Payload           string `gorm:"type:text;not null;comment:不含密钥的原始聚合参数JSON"`
	Applied           bool   `gorm:"not null;index;comment:是否已与聚合增量一并提交"`
	AppliedAt         int64  `gorm:"not null;default:0;comment:聚合提交时间，0表示待处理"`
}

func (log *Log) prepareQuotaData(nodeName string, cacheRead, cacheCreation int64, breakdown bool) (QuotaDataLogParams, error) {
	params := QuotaDataLogParams{Attribution: log.RequestAttribution, EventID: common.NewRequestId(), UserID: log.UserId, Username: log.Username, ModelName: log.ModelName, Quota: log.Quota, CreatedAt: log.CreatedAt, TokenUsed: log.PromptTokens + log.CompletionTokens, PromptTokens: int64(log.PromptTokens), CompletionTokens: int64(log.CompletionTokens), BreakdownKnown: breakdown, CacheReadTokens: cacheRead, CacheCreationTokens: cacheCreation, UseGroup: log.Group, TokenID: log.TokenId, ChannelID: log.ChannelId, NodeName: nodeName}
	payload, err := common.Marshal(params)
	if err != nil {
		return params, err
	}
	log.QuotaDataEventId, log.QuotaDataPayload = params.EventID, string(payload)
	return params, nil
}

func EnqueueQuotaData(params QuotaDataLogParams) (bool, error) {
	if params.EventID == "" || len(params.EventID) > 64 {
		return false, common.NewMessage("Invalid parameters")
	}
	payload, err := common.Marshal(params)
	if err != nil {
		return false, err
	}
	event := QuotaDataEvent{EventID: params.EventID, ProjectId: params.Attribution.ProjectId, DepartmentId: params.Attribution.DepartmentId, SupplierAccountId: params.Attribution.SupplierAccountId, ModelName: params.ModelName, CreatedAt: params.CreatedAt, Payload: string(payload)}
	result := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&event)
	return result.RowsAffected > 0, result.Error
}

// Identity includes the complete immutable ownership snapshot, so moving a
// credential/project or changing procurement assignments never merges history.
func quotaDataBucket(data *QuotaData) map[string]any {
	a := data.RequestAttribution
	return map[string]any{"user_id": data.UserID, "username": data.Username, "model_name": data.ModelName, "created_at": data.CreatedAt, "use_group": data.UseGroup, "token_id": data.TokenID, "channel_id": data.ChannelID, "node_name": data.NodeName,
		"attribution_version": a.AttributionVersion, "project_id": a.ProjectId, "project_code": a.ProjectCode, "project_name": a.ProjectName, "department_id": a.DepartmentId, "department_code": a.DepartmentCode, "department_name": a.DepartmentName, "supplier_account_id": a.SupplierAccountId, "supplier_account_name": a.SupplierAccountName, "procurement_currency": a.ProcurementCurrency, "actual_channel_id": a.ActualChannelId}
}

// ReplayQuotaData re-delivers retained batch-06 consume logs. Applied event IDs
// are immutable, so retries, overlapping pages and concurrent replay are safe.
// Older rows have no delivery payload and deliberately remain untouched.
func ReplayQuotaData(ctx context.Context, start, end int64, after string) (int, string, error) {
	var logs []Log
	err := LOG_DB.WithContext(ctx).Select("quota_data_event_id", "quota_data_payload").Where("type = ? AND created_at >= ? AND created_at < ? AND quota_data_event_id > ?", LogTypeConsume, start, end, after).Order("quota_data_event_id").Limit(500).Find(&logs).Error
	if err != nil {
		return 0, after, err
	}
	queued := 0
	for _, log := range logs {
		var params QuotaDataLogParams
		if err := common.UnmarshalJsonStr(log.QuotaDataPayload, &params); err != nil {
			return queued, after, err
		}
		if params.EventID != log.QuotaDataEventId || params.CreatedAt < start || params.CreatedAt >= end {
			return queued, after, common.NewMessage("Invalid parameters")
		}
		added, err := EnqueueQuotaData(params)
		if err != nil {
			return queued, after, err
		}
		if added {
			queued++
		}
		after = log.QuotaDataEventId
	}
	if len(logs) < 500 {
		after = ""
	}
	return queued, after, nil
}

type ProjectUsageFilter struct {
	Start             int64
	End               int64
	ProjectId         *int
	DepartmentId      *int
	SupplierAccountId *int
	ModelName         string
	GroupBy           string
	Offset            int
	Limit             int
}

type ProjectUsageTotals struct {
	TokenUsed           int64 `json:"token_used"`
	PromptTokens        int64 `json:"prompt_tokens"`
	CompletionTokens    int64 `json:"completion_tokens"`
	CacheReadTokens     int64 `json:"cache_read_tokens"`
	CacheCreationTokens int64 `json:"cache_creation_tokens"`
	Count               int64 `json:"count"`
	BreakdownKnownCount int64 `json:"breakdown_known_count"`
}

type ProjectUsageStat struct {
	ProjectUsageTotals  `gorm:"embedded"`
	ProjectId           int    `json:"project_id"`
	ProjectCode         string `json:"project_code"`
	ProjectName         string `json:"project_name"`
	DepartmentId        int    `json:"department_id"`
	DepartmentCode      string `json:"department_code"`
	DepartmentName      string `json:"department_name"`
	SupplierAccountId   int    `json:"supplier_account_id"`
	SupplierAccountName string `json:"supplier_account_name"`
	ModelName           string `json:"model_name"`
	CreatedAt           int64  `json:"created_at"`
}

type ProjectUsageResult struct {
	Items              []ProjectUsageStat `json:"items"`
	Total              int64              `json:"total"`
	Summary            ProjectUsageTotals `json:"summary"`
	PendingEvents      int64              `json:"pending_events"`
	Start              int64              `json:"start_timestamp"`
	End                int64              `json:"end_timestamp"`
	GroupBy            string             `json:"group_by"`
	CollectionEnabled  bool               `json:"collection_enabled"`
	AggregationEnabled bool               `json:"aggregation_enabled"`
}

const projectUsageSums = "COALESCE(SUM(token_used),0) AS token_used, COALESCE(SUM(prompt_tokens),0) AS prompt_tokens, COALESCE(SUM(completion_tokens),0) AS completion_tokens, COALESCE(SUM(cache_read_tokens),0) AS cache_read_tokens, COALESCE(SUM(cache_creation_tokens),0) AS cache_creation_tokens, COALESCE(SUM(count),0) AS count, COALESCE(SUM(breakdown_known_count),0) AS breakdown_known_count"

func GetProjectUsageStats(actorId int, filter ProjectUsageFilter) (*ProjectUsageResult, error) {
	if filter.Start <= 0 || filter.End <= filter.Start || filter.Start%3600 != 0 || filter.End%3600 != 0 || filter.End-filter.Start > 31*86400 || filter.Offset < 0 || filter.Limit < 1 || filter.Limit > 1000 {
		return nil, common.NewMessage("Invalid parameters")
	}
	projects, root, err := ApplyProjectScope(DB, actorId)
	if err != nil {
		return nil, err
	}
	var projectIds []int
	if !root {
		if err := projects.Pluck("id", &projectIds).Error; err != nil {
			return nil, err
		}
	}
	groups := map[string]string{"project": "project_id", "department": "department_id", "supplier": "supplier_account_id", "model": "model_name", "hour": "created_at"}
	group, ok := groups[filter.GroupBy]
	if !ok {
		return nil, common.NewMessage("Invalid parameters")
	}
	result := &ProjectUsageResult{Items: make([]ProjectUsageStat, 0), Start: filter.Start, End: filter.End, GroupBy: filter.GroupBy, CollectionEnabled: common.LogConsumeEnabled, AggregationEnabled: common.DataExportEnabled}
	var options []*sql.TxOptions
	if !common.UsingMainDatabase(common.DatabaseTypeSQLite) {
		options = append(options, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&QuotaData{}).Where("created_at >= ? AND created_at < ?", filter.Start, filter.End)
		pending := tx.Model(&QuotaDataEvent{}).Where("created_at >= ? AND created_at < ? AND applied = ?", filter.Start, filter.End, false)
		if !root {
			query = query.Where("project_id IN ?", projectIds)
			pending = pending.Where("project_id IN ?", projectIds)
		}
		for _, item := range []struct {
			column string
			value  *int
		}{{"project_id", filter.ProjectId}, {"department_id", filter.DepartmentId}, {"supplier_account_id", filter.SupplierAccountId}} {
			if item.value != nil {
				query = query.Where(item.column+" = ?", *item.value)
				pending = pending.Where(item.column+" = ?", *item.value)
			}
		}
		if filter.ModelName != "" {
			query = query.Where("model_name = ?", filter.ModelName)
			pending = pending.Where("model_name = ?", filter.ModelName)
		}
		if err := pending.Count(&result.PendingEvents).Error; err != nil {
			return err
		}
		if err := query.Session(&gorm.Session{}).Select(projectUsageSums).Scan(&result.Summary).Error; err != nil {
			return err
		}
		if err := tx.Table("(?) AS usage_groups", query.Session(&gorm.Session{}).Select(group).Group(group)).Count(&result.Total).Error; err != nil {
			return err
		}
		selection := group + ", " + projectUsageSums
		switch filter.GroupBy {
		case "project":
			selection += ", MAX(project_code) AS project_code, MAX(project_name) AS project_name"
		case "department":
			selection += ", MAX(department_code) AS department_code, MAX(department_name) AS department_name"
		case "supplier":
			selection += ", MAX(supplier_account_name) AS supplier_account_name"
		}
		return query.Session(&gorm.Session{}).Select(selection).Group(group).Order(group).Offset(filter.Offset).Limit(filter.Limit).Scan(&result.Items).Error
	}, options...)
	return result, err
}
