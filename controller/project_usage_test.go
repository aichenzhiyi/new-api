package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestProjectUsageAggregation(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.Project{}, &model.Department{}, &model.UserProject{}, &model.QuotaData{}, &model.QuotaDataEvent{}))
	legacy := model.QuotaData{UserID: 1, Username: "funding", ModelName: "legacy", CreatedAt: 3600, TokenUsed: 17, Count: 2, Quota: 9}
	require.NoError(t, db.Create(&legacy).Error)
	for _, column := range []string{"attribution_version", "project_id", "project_code", "project_name", "department_id", "department_code", "department_name", "supplier_account_id", "supplier_account_name", "procurement_currency", "actual_channel_id", "prompt_tokens", "completion_tokens", "breakdown_known_count"} {
		require.NoError(t, db.Migrator().DropColumn(&model.QuotaData{}, column))
	}
	require.NoError(t, db.Migrator().DropTable(&model.QuotaDataEvent{}))
	for _, column := range []string{"quota_data_event_id", "quota_data_payload"} {
		require.NoError(t, model.LOG_DB.Migrator().DropColumn(&model.Log{}, column))
	}
	if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		for _, target := range []struct {
			db   *gorm.DB
			file string
		}{{db, "06-project-usage.mysql8.sql"}, {model.LOG_DB, "06-project-usage-logs.mysql8.sql"}} {
			data, err := os.ReadFile("../notes/sql/" + target.file)
			require.NoError(t, err)
			var sql strings.Builder
			for line := range strings.SplitSeq(string(data), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "--") {
					sql.WriteString(line)
					sql.WriteByte('\n')
				}
			}
			require.NoError(t, target.db.Connection(func(connection *gorm.DB) error {
				for range 2 {
					for statement := range strings.SplitSeq(sql.String(), ";") {
						if strings.TrimSpace(statement) != "" {
							if err := connection.Exec(statement).Error; err != nil {
								return err
							}
						}
					}
				}
				return nil
			}))
		}
	}
	for range 2 {
		require.NoError(t, db.AutoMigrate(&model.QuotaData{}, &model.QuotaDataEvent{}))
		require.NoError(t, model.LOG_DB.AutoMigrate(&model.Log{}))
	}
	var upgraded model.QuotaData
	require.NoError(t, db.First(&upgraded, legacy.Id).Error)
	assert.Equal(t, 17, upgraded.TokenUsed)
	assert.Zero(t, upgraded.ProjectId)
	assert.Zero(t, upgraded.BreakdownKnownCount)
	oldExport, oldConsume := common.DataExportEnabled, common.LogConsumeEnabled
	common.DataExportEnabled, common.LogConsumeEnabled = true, true
	model.CacheQuotaDataLock.Lock()
	oldCache := model.CacheQuotaData
	model.CacheQuotaData = make(map[string]*model.QuotaData)
	model.CacheQuotaDataLock.Unlock()
	t.Cleanup(func() {
		common.DataExportEnabled, common.LogConsumeEnabled = oldExport, oldConsume
		model.CacheQuotaDataLock.Lock()
		model.CacheQuotaData = oldCache
		model.CacheQuotaDataLock.Unlock()
	})
	users := []model.User{{Username: "aggregation-root", Role: 100, Status: 1, AuthVersion: 1, AffCode: "agg-root"}, {Username: "aggregation-manager", Role: 1, Status: 1, AuthVersion: 1, AffCode: "agg-member"}, {Username: "aggregation-outsider", Role: 1, Status: 1, AuthVersion: 1, AffCode: "agg-other"}}
	sessions := make([]string, len(users))
	for i := range users {
		require.NoError(t, db.Create(&users[i]).Error)
		_, sessions[i] = createAccessTokenTestSession(t, users[i].Id, users[i].Username)
	}
	projects := []model.Project{{Code: "AGG_A", Name: "Project A", DepartmentId: 10, Enabled: true}, {Code: "AGG_B", Name: "Project B", DepartmentId: 20, Enabled: true}}
	for i := range projects {
		require.NoError(t, db.Create(&projects[i]).Error)
	}
	require.NoError(t, db.Create(&model.UserProject{UserId: users[1].Id, ProjectId: projects[0].Id}).Error)
	engine := gin.New()
	routes := engine.Group("/api/projects", middleware.UserAuth())
	routes.GET("/usage", GetProjectUsageStatistics)
	routes.GET("/:id/usage", GetProjectUsageStatistics)
	routes.POST("/usage/replay", ReplayProjectUsage)
	start := common.GetTimestamp() / 3600 * 3600
	end := start + 3600
	rangeQuery := fmt.Sprintf("start_timestamp=%d&end_timestamp=%d", start, end)
	var events []model.QuotaDataEvent
	t.Run("capture preserves exact tokens and distinct ownership while old totals stay additive", func(t *testing.T) {
		for i := range 4 {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/v1/chat/completions", nil)
			c.Set("username", "funding")
			c.Set(common.RequestIdKey, fmt.Sprintf("shared-business-request-%d", i))
			attribution := types.RequestAttribution{AttributionVersion: 1}
			if i < 3 {
				project := projects[i/2]
				attribution.ProjectId, attribution.ProjectName, attribution.ProjectCode = project.Id, project.Name, project.Code
				attribution.DepartmentId, attribution.SupplierAccountId = project.DepartmentId, 100+i/2
				attribution.SupplierAccountName = "Procurement snapshot"
			}
			common.SetContextKey(c, constant.ContextKeyRequestAttribution, attribution)
			other := model.NewLogOther()
			other.SetPublic("cache_tokens", 3)
			other.SetPublic("cache_write_tokens", 2)
			model.RecordConsumeLog(c, users[1].Id, model.RecordConsumeLogParams{ModelName: fmt.Sprintf("model-%d", i%2), TokenId: 500 + i, PromptTokens: 10, CompletionTokens: 20, Quota: 50, ChannelId: 7, Group: "default", Other: other})
		}
		require.NoError(t, db.Find(&events).Error)
		require.Len(t, events, 4)
		for _, event := range events {
			assert.False(t, event.Applied)
		}
		// Process restart: no memory cache survives, durable records still do.
		model.CacheQuotaDataLock.Lock()
		model.CacheQuotaData = make(map[string]*model.QuotaData)
		model.CacheQuotaDataLock.Unlock()
		require.NoError(t, model.FlushQuotaDataCache())
		require.NoError(t, model.FlushQuotaDataCache())
		global, err := model.GetProjectUsageStats(users[0].Id, model.ProjectUsageFilter{Start: start, End: end, GroupBy: "project", Limit: 100})
		require.NoError(t, err)
		require.Len(t, global.Items, 3)
		assert.Equal(t, int64(120), global.Summary.TokenUsed)
		assert.Equal(t, int64(40), global.Summary.PromptTokens)
		assert.Equal(t, int64(80), global.Summary.CompletionTokens)
		assert.Equal(t, int64(12), global.Summary.CacheReadTokens)
		assert.Equal(t, int64(8), global.Summary.CacheCreationTokens)
		var sum int64
		for _, row := range global.Items {
			sum += row.TokenUsed
		}
		assert.Equal(t, global.Summary.TokenUsed, sum)
		original, err := model.GetAllQuotaDates(start, end-1, "")
		require.NoError(t, err)
		var total int
		for _, row := range original {
			total += row.TokenUsed
		}
		assert.Equal(t, 120, total)
		var user model.User
		require.NoError(t, db.First(&user, users[1].Id).Error)
		assert.Zero(t, user.UsedQuota)
	})
	t.Run("duplicate delivery and replay repair missing queues without double accumulation", func(t *testing.T) {
		var params model.QuotaDataLogParams
		require.NoError(t, common.UnmarshalJsonStr(events[0].Payload, &params))
		added, err := model.EnqueueQuotaData(params)
		require.NoError(t, err)
		assert.False(t, added)
		queued, next, err := model.ReplayQuotaData(context.Background(), start, end, "")
		require.NoError(t, err)
		assert.Zero(t, queued)
		assert.Empty(t, next)
		// A crash between log insert and primary enqueue leaves a replayable payload.
		params.EventID = "missing-delivery"
		params.CreatedAt = start + 5
		payload, err := common.Marshal(params)
		require.NoError(t, err)
		log := model.Log{QuotaDataEventId: params.EventID, QuotaDataPayload: string(payload), CreatedAt: params.CreatedAt, Type: model.LogTypeConsume}
		require.NoError(t, model.LOG_DB.Create(&log).Error)
		queued, _, err = model.ReplayQuotaData(context.Background(), start, end, "")
		require.NoError(t, err)
		assert.Equal(t, 1, queued)
		require.NoError(t, model.FlushQuotaDataCache())
		queued, _, err = model.ReplayQuotaData(context.Background(), start, end, "")
		require.NoError(t, err)
		assert.Zero(t, queued)
		response := accessTokenRequest(engine, "POST", "/api/projects/usage/replay?"+rangeQuery, sessions[0], "", "")
		require.Contains(t, response.Body.String(), `"success":true`)
		assert.Contains(t, response.Body.String(), `"queued":0`)
	})
	t.Run("failed writes rollback markers and preserve legacy memory for retry", func(t *testing.T) {
		params := model.QuotaDataLogParams{EventID: "retry-after-failure", UserID: users[1].Id, CreatedAt: start, TokenUsed: 7, ModelName: "retry", Attribution: types.RequestAttribution{ProjectId: projects[0].Id}}
		_, err := model.EnqueueQuotaData(params)
		require.NoError(t, err)
		model.LogQuotaData(model.QuotaDataLogParams{UserID: users[1].Id, CreatedAt: start, TokenUsed: 9, ModelName: "legacy-memory"})
		failure := errors.New("forced bucket write failure")
		require.NoError(t, db.Callback().Create().Before("gorm:create").Register("test:aggregation_failure", func(tx *gorm.DB) {
			if tx.Statement.Table == "quota_data" {
				tx.AddError(failure)
			}
		}))
		err = model.FlushQuotaDataCache()
		assert.ErrorIs(t, err, failure)
		require.NoError(t, db.Callback().Create().Remove("test:aggregation_failure"))
		var event model.QuotaDataEvent
		require.NoError(t, db.Where("event_id = ?", params.EventID).First(&event).Error)
		assert.False(t, event.Applied)
		model.CacheQuotaDataLock.Lock()
		assert.Len(t, model.CacheQuotaData, 1)
		model.CacheQuotaDataLock.Unlock()
		var wait sync.WaitGroup
		results := make(chan error, 2)
		for range 2 {
			wait.Go(func() { results <- model.FlushQuotaDataCache() })
		}
		wait.Wait()
		close(results)
		for err := range results {
			require.NoError(t, err)
		}
		var rows []model.QuotaData
		require.NoError(t, db.Where("model_name = ?", params.ModelName).Find(&rows).Error)
		require.Len(t, rows, 1)
		assert.Equal(t, 7, rows[0].TokenUsed)
	})
	t.Run("statistics enforce current projects for every grouping and reject forged ranges", func(t *testing.T) {
		for _, group := range []string{"project", "department", "supplier", "model", "hour"} {
			response := accessTokenRequest(engine, "GET", "/api/projects/usage?"+rangeQuery+"&group_by="+group, sessions[1], "", "")
			var body struct {
				Success bool
				Data    model.ProjectUsageResult
			}
			require.NoError(t, common.Unmarshal(response.Body.Bytes(), &body))
			require.True(t, body.Success, response.Body.String())
			assert.Equal(t, int64(97), body.Data.Summary.TokenUsed)
		}
		page, err := model.GetProjectUsageStats(users[0].Id, model.ProjectUsageFilter{Start: start, End: end, GroupBy: "project", Limit: 1})
		require.NoError(t, err)
		assert.Len(t, page.Items, 1)
		assert.Equal(t, int64(3), page.Total)
		assert.Equal(t, int64(166), page.Summary.TokenUsed)
		for _, filter := range []model.ProjectUsageFilter{
			{Start: start, End: end, GroupBy: "department", Limit: 100, DepartmentId: &projects[0].DepartmentId},
			{Start: start, End: end, GroupBy: "model", Limit: 100, ProjectId: &projects[0].Id},
		} {
			result, err := model.GetProjectUsageStats(users[0].Id, filter)
			require.NoError(t, err)
			expected := int64(90)
			if filter.ProjectId != nil {
				expected = 97
			}
			assert.Equal(t, expected, result.Summary.TokenUsed)
		}
		response := accessTokenRequest(engine, "GET", fmt.Sprintf("/api/projects/%d/usage?%s", projects[1].Id, rangeQuery), sessions[1], "", "")
		assert.Equal(t, http.StatusForbidden, response.Code)
		response = accessTokenRequest(engine, "POST", "/api/projects/usage/replay?"+rangeQuery, sessions[1], "", "")
		assert.Equal(t, http.StatusForbidden, response.Code)
		response = accessTokenRequest(engine, "GET", "/api/projects/usage?"+rangeQuery+"&project_id=0", sessions[1], "", "")
		assert.Contains(t, response.Body.String(), `"token_used":0`)
		response = accessTokenRequest(engine, "GET", "/api/projects/usage?start_timestamp=1&end_timestamp=3600", sessions[1], "", "")
		assert.Contains(t, response.Body.String(), `"success":false`)
		require.NoError(t, db.Where("user_id = ?", users[1].Id).Delete(&model.UserProject{}).Error)
		response = accessTokenRequest(engine, "GET", "/api/projects/usage?"+rangeQuery, sessions[1], "", "")
		assert.Contains(t, response.Body.String(), `"token_used":0`)
	})
	t.Run("same credential within one hour separates department procurement and project snapshots", func(t *testing.T) {
		base := model.QuotaDataLogParams{UserID: users[1].Id, Username: "funding", CreatedAt: start + 10, TokenID: 500, ChannelID: 7, NodeName: "node-a", UseGroup: "default", ModelName: "same-credential", TokenUsed: 11, PromptTokens: 4, CompletionTokens: 7, BreakdownKnown: true, Quota: 5, Attribution: types.RequestAttribution{AttributionVersion: 1, ProjectId: projects[0].Id, DepartmentId: 10, SupplierAccountId: 100}}
		for i := range 4 {
			params := base
			params.EventID = fmt.Sprintf("same-key-snapshot-%d", i)
			switch i {
			case 1:
				params.Attribution.DepartmentId = 20
			case 2:
				params.Attribution.SupplierAccountId = 200
			case 3:
				params.Attribution.ProjectId = projects[1].Id
			}
			added, err := model.EnqueueQuotaData(params)
			require.NoError(t, err)
			assert.True(t, added)
		}
		require.NoError(t, model.FlushQuotaDataCache())
		var rows []model.QuotaData
		require.NoError(t, db.Where("model_name = ?", base.ModelName).Find(&rows).Error)
		require.Len(t, rows, 4)
		for _, row := range rows {
			assert.Equal(t, 11, row.TokenUsed)
			assert.Equal(t, 1, row.Count)
		}
		legacyStats, err := model.GetProjectUsageStats(users[0].Id, model.ProjectUsageFilter{Start: 3600, End: 7200, GroupBy: "project", Limit: 10})
		require.NoError(t, err)
		assert.Equal(t, int64(17), legacyStats.Summary.TokenUsed)
		assert.Zero(t, legacyStats.Summary.BreakdownKnownCount)
	})
}
