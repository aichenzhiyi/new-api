package controller

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/types"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestProjectCredentialsAndAttribution(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.Department{}, &model.Project{}, &model.UserProject{}, &model.UserOrganization{}, &model.Token{}, &model.Model{}, &model.Vendor{}, &model.EnterpriseModel{}, &model.EnterpriseModelProject{}, &model.SupplierAccount{}, &model.Channel{}, &model.Ability{}, &model.Task{}, &model.Midjourney{}, &model.SystemTask{}))
	legacyToken := model.Token{UserId: -999, Key: "migrationlegacykey", Status: 1, Name: "Before batch 05", UnlimitedQuota: true, ExpiredTime: -1}
	require.NoError(t, db.Create(&legacyToken).Error)
	legacyLog := model.Log{UserId: -999, CreatedAt: 1, Type: model.LogTypeConsume, PromptTokens: 11, CompletionTokens: 22, RequestId: "legacy-request"}
	require.NoError(t, model.LOG_DB.Create(&legacyLog).Error)
	require.NoError(t, db.Migrator().DropColumn(&model.Token{}, "project_id"))
	legacyMJ := model.Midjourney{MjId: "legacy-mj", UserId: -999, Prompt: "existing task"}
	require.NoError(t, db.Create(&legacyMJ).Error)
	require.NoError(t, db.Migrator().DropColumn(&model.Midjourney{}, "attribution_data"))
	require.NoError(t, db.Migrator().DropColumn(&model.Midjourney{}, "request_id"))
	for _, column := range []string{"attribution_version", "project_id", "project_code", "project_name", "department_id", "department_code", "department_name", "actual_channel_id", "supplier_account_id", "supplier_account_name", "procurement_currency", "usage_source"} {
		require.NoError(t, model.LOG_DB.Migrator().DropColumn(&model.Log{}, column))
	}
	if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		for _, target := range []struct {
			db   *gorm.DB
			file string
		}{{db, "05-project-credentials.mysql8.sql"}, {model.LOG_DB, "05-project-usage-logs.mysql8.sql"}} {
			data, err := os.ReadFile("../notes/sql/" + target.file)
			require.NoError(t, err)
			var script strings.Builder
			for line := range strings.SplitSeq(string(data), "\n") {
				if !strings.HasPrefix(strings.TrimSpace(line), "--") {
					script.WriteString(line)
					script.WriteByte('\n')
				}
			}
			require.NoError(t, target.db.Connection(func(connection *gorm.DB) error {
				for range 2 {
					for statement := range strings.SplitSeq(script.String(), ";") {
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
		require.NoError(t, db.AutoMigrate(&model.Token{}, &model.Midjourney{}))
		require.NoError(t, model.LOG_DB.AutoMigrate(&model.Log{}))
	}
	var upgradedToken model.Token
	require.NoError(t, db.First(&upgradedToken, legacyToken.Id).Error)
	assert.Zero(t, upgradedToken.ProjectId)
	assert.Equal(t, legacyToken.Key, upgradedToken.Key)
	var upgradedMJ model.Midjourney
	require.NoError(t, db.First(&upgradedMJ, legacyMJ.Id).Error)
	assert.Equal(t, "existing task", upgradedMJ.Prompt)
	assert.Empty(t, upgradedMJ.AttributionData)
	assert.Empty(t, upgradedMJ.RequestId)
	var upgradedLog model.Log
	require.NoError(t, model.LOG_DB.First(&upgradedLog, legacyLog.Id).Error)
	assert.Zero(t, upgradedLog.AttributionVersion)
	assert.Zero(t, upgradedLog.ProjectId)
	assert.Equal(t, 11, upgradedLog.PromptTokens)
	assert.Equal(t, 22, upgradedLog.CompletionTokens)
	require.NoError(t, model.LOG_DB.Delete(&upgradedLog).Error)
	previousLog := common.LogConsumeEnabled
	common.LogConsumeEnabled = true
	t.Cleanup(func() { common.LogConsumeEnabled = previousLog })
	users := make([]model.User, 4)
	credentials := make([]string, 4)
	identities := make([]service.AuthIdentity, 4)
	for i := range users {
		role := common.RoleCommonUser
		if i == 0 {
			role = common.RoleRootUser
		}
		users[i] = model.User{Username: fmt.Sprintf("project-key-%d", i), Password: "unused", Role: role, Status: common.UserStatusEnabled, Group: "default", AuthVersion: 1, Quota: 1000000, AffCode: fmt.Sprintf("projectkey-%d", i)}
		require.NoError(t, db.Create(&users[i]).Error)
		require.NoError(t, model.PublishUserAuthCache(users[i].Id))
		identities[i], credentials[i] = createAccessTokenTestSession(t, users[i].Id, fmt.Sprintf("project-key-%d", i))
	}
	department := model.Department{Code: "PK_DEPT", Name: "Original department", Enabled: true}
	_, err := model.SaveDepartment(&department)
	require.NoError(t, err)
	projects := []model.Project{{Code: "PK_A", Name: "A", DepartmentId: department.Id, Enabled: true}, {Code: "PK_B", Name: "B", DepartmentId: department.Id, Enabled: true}}
	for i := range projects {
		_, err := model.SaveProject(&projects[i])
		require.NoError(t, err)
	}
	for _, link := range []model.UserProject{{UserId: users[1].Id, ProjectId: projects[0].Id}, {UserId: users[1].Id, ProjectId: projects[1].Id}, {UserId: users[2].Id, ProjectId: projects[0].Id}} {
		require.NoError(t, db.Create(&link).Error)
	}
	metadata := []model.Model{{ModelName: "project-a", Status: 1}, {ModelName: "project-b", Status: 1}}
	for i := range metadata {
		require.NoError(t, db.Create(&metadata[i]).Error)
		profile := model.EnterpriseModel{ModelId: metadata[i].Id, DeploymentType: "cloud", ProjectIds: []int{projects[i].Id}}
		_, err := model.SaveEnterpriseModel(users[0].Id, &profile)
		require.NoError(t, err)
	}
	vendor := model.Vendor{Name: "Ledger vendor"}
	require.NoError(t, db.Create(&vendor).Error)
	accounts := []model.SupplierAccount{{Code: "PK_BUY_A", Name: "Purchase A", VendorId: vendor.Id, Currency: "CNY", Enabled: true, ChannelIds: []int{}}, {Code: "PK_BUY_B", Name: "Purchase B", VendorId: vendor.Id, Currency: "USD", Enabled: true, ChannelIds: []int{}}}
	channels := []model.Channel{{Name: "Route A", Type: 1, Status: 1, Key: "private-upstream-A", Models: "project-a,project-b", Group: "default"}, {Name: "Route B", Type: 1, Status: 1, Key: "private-upstream-B", Models: "project-a,project-b", Group: "default"}}
	for i := range channels {
		require.NoError(t, db.Create(&channels[i]).Error)
		accounts[i].ChannelIds = []int{channels[i].Id}
		_, err := model.SaveSupplierAccount(users[0].Id, &accounts[i])
		require.NoError(t, err)
	}
	engine := gin.New()
	engine.Use(middleware.RequestId())
	routes := engine.Group("/api/token", middleware.UserAuth(), middleware.TokenOperationAudit())
	routes.POST("/", AddToken)
	routes.PUT("/", UpdateToken)
	routes.GET("/", GetAllTokens)
	routes.GET("/:id", GetToken)
	routes.POST("/:id/key", GetTokenKey)
	routes.POST("/:id/rotate", RotateToken)
	routes.POST("/batch/keys", GetTokenKeysBatch)
	routes.DELETE("/:id", DeleteToken)
	routes.POST("/batch", DeleteTokenBatch)
	engine.GET("/api/projects/:id/usage-logs", middleware.UserAuth(), GetProjectUsage)
	var submitted *model.Task
	engine.POST("/v1/test", middleware.TokenAuth(), func(c *gin.Context) {
		if apiErr := middleware.SetupContextForSelectedChannel(c, &channels[0], c.Query("model")); apiErr != nil {
			c.JSON(apiErr.StatusCode, gin.H{"error": apiErr.Error()})
			return
		}
		if c.Query("retry") == "1" {
			if apiErr := middleware.SetupContextForSelectedChannel(c, &channels[1], c.Query("model")); apiErr != nil {
				c.JSON(apiErr.StatusCode, gin.H{"error": apiErr.Error()})
				return
			}
		}
		attribution, ok := common.GetContextKeyType[types.RequestAttribution](c, constant.ContextKeyRequestAttribution)
		require.True(t, ok)
		if c.Query("async") == "1" {
			submitted = model.InitTask("test", &relaycommon.RelayInfo{Attribution: attribution, RequestId: c.GetString(common.RequestIdKey), UserId: c.GetInt("id"), UsingGroup: "default", ChannelMeta: &relaycommon.ChannelMeta{ChannelId: channels[1].Id}})
			require.NoError(t, db.Create(submitted).Error)
		}
		channelId := common.GetContextKeyInt(c, constant.ContextKeyChannelId)
		if c.Query("failure") == "1" {
			model.RecordErrorLog(c, c.GetInt("id"), channelId, c.Query("model"), "project key", "upstream failed", c.GetInt("token_id"), 1, false, "default", model.NewLogOther())
			c.Status(http.StatusBadGateway)
			return
		}
		model.RecordConsumeLog(c, c.GetInt("id"), model.RecordConsumeLogParams{ChannelId: channelId, PromptTokens: 100, CompletionTokens: 200, ModelName: c.Query("model"), TokenId: c.GetInt("token_id"), TokenName: "project key", Quota: 300, IsStream: c.Query("stream") == "1", UsageSource: "upstream", Other: model.NewLogOther()})
		common.ApiSuccess(c, nil)
	})
	createBody := fmt.Sprintf(`{"name":"project key","project_id":%d,"unlimited_quota":true,"expired_time":-1}`, projects[0].Id)
	created := accessTokenRequest(engine, "POST", "/api/token/", credentials[1], "", createBody)
	require.Contains(t, created.Body.String(), `"success":true`)
	var token model.Token
	require.NoError(t, db.Where("user_id = ?", users[1].Id).First(&token).Error)
	assert.Equal(t, projects[0].Id, token.ProjectId)
	assert.False(t, token.AllowUserQuotaQuery)
	call := func(key, path string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", path, strings.NewReader(`{"project_id":999999}`))
		req.Header.Set("Authorization", "Bearer sk-"+key)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		return w
	}

	t.Run("project credentials and keys are shared only with current project managers", func(t *testing.T) {
		for _, i := range []int{0, 1, 2} {
			response := accessTokenRequest(engine, "GET", fmt.Sprintf("/api/token/%d", token.Id), credentials[i], "", "")
			assert.Contains(t, response.Body.String(), `"success":true`)
		}
		response := accessTokenRequest(engine, "POST", fmt.Sprintf("/api/token/%d/key", token.Id), credentials[3], "", "")
		assert.NotContains(t, response.Body.String(), token.Key)
		response = accessTokenRequest(engine, "POST", "/api/token/batch/keys", credentials[3], "", fmt.Sprintf(`{"ids":[%d]}`, token.Id))
		assert.NotContains(t, response.Body.String(), token.Key)
		response = accessTokenRequest(engine, "POST", "/api/token/", credentials[3], "", createBody)
		assert.Contains(t, response.Body.String(), `"success":false`)
	})
	t.Run("streaming failure and retry record exactly the original quantities and actual route", func(t *testing.T) {
		for _, path := range []string{"/v1/test?model=project-a&stream=1", "/v1/test?model=project-a&retry=1&async=1"} {
			response := call(token.Key, path)
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		}
		require.Equal(t, http.StatusBadGateway, call(token.Key, "/v1/test?model=project-a&retry=1&failure=1").Code)
		require.Equal(t, http.StatusForbidden, call(token.Key, "/v1/test?model=project-b").Code)
		var logs []model.Log
		require.NoError(t, model.LOG_DB.Where("token_id = ?", token.Id).Order("id").Find(&logs).Error)
		require.Len(t, logs, 3)
		assert.True(t, logs[0].IsStream)
		assert.Equal(t, 100, logs[0].PromptTokens)
		assert.Equal(t, 200, logs[0].CompletionTokens)
		assert.Equal(t, accounts[0].Id, logs[0].SupplierAccountId)
		assert.Equal(t, accounts[1].Id, logs[1].SupplierAccountId)
		assert.Equal(t, channels[1].Id, logs[1].ChannelId)
		assert.Equal(t, channels[1].Id, logs[1].ActualChannelId)
		assert.Equal(t, "none", logs[2].UsageSource)
		assert.Zero(t, logs[2].PromptTokens)
		assert.Equal(t, projects[0].Id, logs[2].ProjectId)
		var user model.User
		require.NoError(t, db.First(&user, users[1].Id).Error)
		assert.Equal(t, 1000000, user.Quota, "attribution-only logging must not introduce any extra charge")
	})
	t.Run("rotation and rebinding preserve history and async snapshots", func(t *testing.T) {
		oldKey := token.Key
		path := fmt.Sprintf("/api/token/%d/rotate", token.Id)
		response := accessTokenRequest(engine, "POST", path, credentials[2], "", "")
		require.Equal(t, http.StatusForbidden, response.Code)
		contextJSON, err := common.Marshal(map[string]int{"token_id": token.Id})
		require.NoError(t, err)
		binding, err := service.BindVerificationOperation(service.VerificationOperation{Scope: service.VerificationScopeAPITokenRotate, Context: contextJSON})
		require.NoError(t, err)
		proof, _, err := service.IssueSecurityProof(identities[2], service.VerificationMethodPassword, binding)
		require.NoError(t, err)
		wrongBinding, err := service.BindVerificationOperation(service.VerificationOperation{Scope: service.VerificationScopeAPITokenRotate, Context: []byte(fmt.Sprintf(`{"token_id":%d}`, token.Id+1))})
		require.NoError(t, err)
		wrongProof, _, err := service.IssueSecurityProof(identities[2], service.VerificationMethodPassword, wrongBinding)
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, accessTokenRequest(engine, "POST", path, credentials[2], wrongProof, "").Code)
		response = accessTokenRequest(engine, "POST", path, credentials[2], proof, "")
		require.Contains(t, response.Body.String(), `"success":true`)
		assert.Equal(t, http.StatusForbidden, accessTokenRequest(engine, "POST", path, credentials[2], proof, "").Code)
		require.NoError(t, db.First(&token, token.Id).Error)
		assert.NotEqual(t, oldKey, token.Key)
		assert.NotEqual(t, http.StatusOK, call(oldKey, "/v1/test?model=project-a").Code)
		newProject := projects[1].Id
		require.NoError(t, model.SaveProjectToken(users[1].Id, &token, &newProject, false))
		response = call(token.Key, "/v1/test?model=project-b")
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		require.NotNil(t, submitted)
		var task model.Task
		require.NoError(t, db.First(&task, submitted.ID).Error)
		require.NotNil(t, task.PrivateData.Attribution)
		assert.Equal(t, projects[0].Id, task.PrivateData.Attribution.ProjectId)
		// One funding user owns both projects: the credential project must still
		// restrict single/batch asynchronous lookups and legacy MJ follow-ups.
		requestContext, _ := gin.CreateTestContext(httptest.NewRecorder())
		common.SetContextKey(requestContext, constant.ContextKeyRequestAttribution, types.RequestAttribution{ProjectId: projects[1].Id})
		_, exists, err := model.GetByTaskId(users[1].Id, task.TaskID, requestContext)
		require.NoError(t, err)
		assert.False(t, exists)
		tasks, err := model.GetByTaskIdsForPlatforms(users[1].Id, []constant.TaskPlatform{task.Platform}, []string{task.TaskID}, requestContext)
		require.NoError(t, err)
		assert.Empty(t, tasks)
		common.SetContextKey(requestContext, constant.ContextKeyRequestAttribution, types.RequestAttribution{ProjectId: projects[0].Id})
		_, exists, err = model.GetByTaskId(users[1].Id, task.TaskID, requestContext)
		require.NoError(t, err)
		assert.True(t, exists)
		encodedAttribution, err := common.Marshal(task.PrivateData.Attribution)
		require.NoError(t, err)
		mj := model.Midjourney{UserId: users[1].Id, MjId: "project-mj", AttributionData: string(encodedAttribution)}
		require.NoError(t, db.Create(&mj).Error)
		assert.NotNil(t, model.GetByMJId(users[1].Id, mj.MjId, requestContext))
		common.SetContextKey(requestContext, constant.ContextKeyRequestAttribution, types.RequestAttribution{ProjectId: projects[1].Id})
		assert.Nil(t, model.GetByMJId(users[1].Id, mj.MjId, requestContext))
		assert.Empty(t, model.GetByMJIds(users[1].Id, []string{mj.MjId}, requestContext))
		// Non-billable MJ operations also need durable project isolation.
		freeTask := &model.Midjourney{}
		_, err = service.PrepareMidjourneyTaskBilling(&relaycommon.RelayInfo{Attribution: *task.PrivateData.Attribution, RequestId: task.PrivateData.RequestID}, freeTask, 0, false)
		require.NoError(t, err)
		assert.NotEmpty(t, freeTask.AttributionData)
		model.RecordTaskBillingLog(model.RecordTaskBillingLogParams{UserId: users[1].Id, LogType: model.LogTypeRefund, TokenId: token.Id, ChannelId: channels[1].Id, Attribution: *task.PrivateData.Attribution, RequestId: task.PrivateData.RequestID, Other: model.NewLogOther()})
		var last model.Log
		require.NoError(t, model.LOG_DB.Last(&last).Error)
		assert.Equal(t, projects[0].Id, last.ProjectId)
		assert.Equal(t, task.PrivateData.RequestID, last.RequestId)
		require.NoError(t, db.Model(&model.Project{}).Where("id = ?", projects[0].Id).Update("name", "Renamed").Error)
		var first model.Log
		require.NoError(t, model.LOG_DB.First(&first).Error)
		assert.Equal(t, "A", first.ProjectName)
		assert.Equal(t, "Original department", first.DepartmentName)
	})
	t.Run("project usage rejects outsiders and returns credential-free fields", func(t *testing.T) {
		path := fmt.Sprintf("/api/projects/%d/usage-logs", projects[0].Id)
		response := accessTokenRequest(engine, "GET", path, credentials[2], "", "")
		require.Contains(t, response.Body.String(), `"success":true`)
		assert.Contains(t, response.Body.String(), `"prompt_tokens":100`)
		for _, secret := range []string{token.Key, "private-upstream-A", "private-upstream-B", `"other"`, `"content"`, `"ip"`} {
			assert.NotContains(t, response.Body.String(), secret)
		}
		response = accessTokenRequest(engine, "GET", path, credentials[3], "", "")
		assert.Equal(t, http.StatusForbidden, response.Code)
		require.NoError(t, db.Where("user_id = ?", users[2].Id).Delete(&model.UserProject{}).Error)
		response = accessTokenRequest(engine, "GET", path, credentials[2], "", "")
		assert.Equal(t, http.StatusForbidden, response.Code)
	})
	t.Run("two projects calling the same shared model keep separate attribution", func(t *testing.T) {
		shared := model.Model{ModelName: "project-shared", Status: 1}
		require.NoError(t, db.Create(&shared).Error)
		_, err := model.SaveEnterpriseModel(users[0].Id, &model.EnterpriseModel{ModelId: shared.Id, DeploymentType: "cloud", Shared: true, ProjectIds: []int{}})
		require.NoError(t, err)
		first := model.Token{UserId: users[1].Id, Key: "sharedmodelprojectA", Name: "shared model key", Status: 1, ExpiredTime: -1, UnlimitedQuota: true}
		projectId := projects[0].Id
		require.NoError(t, model.SaveProjectToken(users[1].Id, &first, &projectId, true))
		for _, key := range []string{first.Key, token.Key} {
			require.Equal(t, http.StatusOK, call(key, "/v1/test?model=project-shared").Code)
		}
		var logs []model.Log
		require.NoError(t, model.LOG_DB.Where("model_name = ?", shared.ModelName).Order("id").Find(&logs).Error)
		require.Len(t, logs, 2)
		assert.Equal(t, projects[0].Id, logs[0].ProjectId)
		assert.Equal(t, projects[1].Id, logs[1].ProjectId)
		assert.Equal(t, logs[0].PromptTokens, logs[1].PromptTokens)
		assert.Equal(t, logs[0].CompletionTokens, logs[1].CompletionTokens)
		_, err = model.GetTokenByKey("", true)
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})
	t.Run("disabled projects revoked funding owners and deleted credentials stop new calls", func(t *testing.T) {
		server := miniredis.RunT(t)
		client := redis.NewClient(&redis.Options{Addr: server.Addr()})
		oldEnabled, oldClient := common.RedisEnabled, common.RDB
		common.RedisEnabled, common.RDB = true, client
		t.Cleanup(func() { common.RedisEnabled, common.RDB = oldEnabled, oldClient; require.NoError(t, client.Close()) })
		_, err := model.GetTokenByKey(token.Key, true)
		require.NoError(t, err)
		// Read the populated cache once before revocation to exercise cache hydration.
		cached, err := model.GetTokenByKey(token.Key, false)
		require.NoError(t, err)
		assert.Equal(t, projects[1].Id, cached.ProjectId)
		require.NoError(t, client.Ping(context.Background()).Err())
		require.NoError(t, db.Model(&model.Project{}).Where("id = ?", projects[1].Id).Update("enabled", false).Error)
		assert.NotEqual(t, http.StatusOK, call(token.Key, "/v1/test?model=project-b").Code)
		token.Status = common.TokenStatusDisabled
		require.NoError(t, model.SaveProjectToken(users[1].Id, &token, nil, false))
		token.Status = common.TokenStatusEnabled
		require.NoError(t, model.SaveProjectToken(users[1].Id, &token, nil, false))
		require.NoError(t, db.Model(&model.Project{}).Where("id = ?", projects[1].Id).Update("enabled", true).Error)
		require.NoError(t, db.Where("user_id = ?", users[1].Id).Delete(&model.UserProject{}).Error)
		assert.NotEqual(t, http.StatusOK, call(token.Key, "/v1/test?model=project-b").Code)
		_, err = model.DeleteProjectTokens(users[0].Id, []int{token.Id})
		require.NoError(t, err)
		_, err = model.ResolveTokenAttribution(token.Id, token.UserId, token.Key)
		assert.Error(t, err)
		var audits []model.AuditLog
		require.NoError(t, model.LOG_DB.Find(&audits).Error)
		encoded, err := common.Marshal(audits)
		require.NoError(t, err)
		assert.NotContains(t, string(encoded), token.Key)
		assert.NotContains(t, string(encoded), "private-upstream-A")
	})
	t.Run("legacy unbound usage stays unassigned", func(t *testing.T) {
		legacy := model.Token{UserId: users[3].Id, Key: "legacyprojecttest", Name: "legacy", Status: 1, ExpiredTime: -1, UnlimitedQuota: true}
		require.NoError(t, db.Create(&legacy).Error)
		require.Equal(t, http.StatusOK, call(legacy.Key, "/v1/test?model=project-a").Code)
		var log model.Log
		require.NoError(t, model.LOG_DB.Last(&log).Error)
		assert.Zero(t, log.ProjectId)
		assert.Equal(t, 1, log.AttributionVersion)
	})
}
