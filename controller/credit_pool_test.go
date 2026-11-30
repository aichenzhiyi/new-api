package controller

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCreditPoolManagement(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.Department{}, &model.Project{}, &model.UserProject{}, &model.UserOrganization{}, &model.Model{}, &model.Vendor{}, &model.Channel{}, &model.Ability{}, &model.SupplierAccount{}, &model.EnterpriseModel{}, &model.EnterpriseModelProject{}, &model.SystemTask{}))
	legacy := model.SupplierAccount{Code: "PRE07", Name: "Existing procurement", Currency: "CNY"}
	require.NoError(t, db.Create(&legacy).Error)
	for range 2 {
		require.NoError(t, db.AutoMigrate(&model.CreditPool{}, &model.CreditPoolProject{}, &model.CreditPoolModel{}, &model.CreditPoolChannel{}, &model.CreditPoolRevision{}))
	}
	if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		script, err := os.ReadFile("../notes/sql/07-credit-pools.mysql8.sql")
		require.NoError(t, err)
		var sql strings.Builder
		for line := range strings.SplitSeq(string(script), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "--") {
				sql.WriteString(line)
				sql.WriteByte('\n')
			}
		}
		for range 2 {
			for statement := range strings.SplitSeq(sql.String(), ";") {
				if strings.TrimSpace(statement) != "" {
					require.NoError(t, db.Exec(statement).Error)
				}
			}
		}
	}
	if common.UsingMainDatabase(common.DatabaseTypeMySQL) {
		var missing int64
		require.NoError(t, db.Raw("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name IN ('credit_pools','credit_pool_projects','credit_pool_models','credit_pool_channels','credit_pool_revisions') AND column_comment = ''").Scan(&missing).Error)
		assert.Zero(t, missing)
	}
	users := make([]model.User, 4)
	sessions := make([]string, 4)
	for i := range users {
		role := 1
		if i == 0 {
			role = 100
		}
		if i == 3 {
			role = 10
		}
		users[i] = model.User{Username: fmt.Sprintf("pool-manager-%d", i), Role: role, Status: 1, AuthVersion: 1, AffCode: fmt.Sprintf("poolaff%d", i), Quota: 123456}
		require.NoError(t, db.Create(&users[i]).Error)
		_, sessions[i] = createAccessTokenTestSession(t, users[i].Id, users[i].Username)
	}
	department := model.Department{Code: "POOL_DEPT", Name: "Pool department", Enabled: true}
	_, err := model.SaveDepartment(&department)
	require.NoError(t, err)
	projects := []model.Project{{Code: "POOL_A", Name: "Project A", DepartmentId: department.Id, Enabled: true}, {Code: "POOL_B", Name: "Secret Project B", DepartmentId: department.Id, Enabled: true}}
	for i := range projects {
		_, err := model.SaveProject(&projects[i])
		require.NoError(t, err)
	}
	require.NoError(t, db.Create(&model.UserProject{UserId: users[1].Id, ProjectId: projects[0].Id}).Error)
	require.NoError(t, db.Create(&model.UserProject{UserId: users[2].Id, ProjectId: projects[1].Id}).Error)
	vendor := model.Vendor{Name: "Pool vendor"}
	require.NoError(t, db.Create(&vendor).Error)
	accounts := []model.SupplierAccount{{Code: "POOL_BUY_A", Name: "Purchase A", VendorId: vendor.Id, Currency: "CNY", AccountRef: "private-procurement-id", ContractRef: "private-contract", Enabled: true, ChannelIds: []int{}}, {Code: "POOL_BUY_B", Name: "Purchase B", VendorId: vendor.Id, Currency: "USD", Enabled: true, ChannelIds: []int{}}}
	channels := []model.Channel{{Name: "Pool route A", Type: 1, Status: 1, Models: "qwen-plus,qwen-max", Key: "private-upstream-key"}, {Name: "Pool route B", Type: 1, Status: 1, Models: "qwen-plus", Key: "other-private-key"}}
	for i := range channels {
		require.NoError(t, db.Create(&channels[i]).Error)
		accounts[i].ChannelIds = []int{channels[i].Id}
		_, err := model.SaveSupplierAccount(users[0].Id, &accounts[i])
		require.NoError(t, err)
	}
	metadata := []model.Model{{ModelName: "qwen-plus", Status: 1}, {ModelName: "qwen-max", Status: 1}, {ModelName: "secret-b-model", Status: 1}}
	for i := range metadata {
		require.NoError(t, db.Create(&metadata[i]).Error)
		profile := model.EnterpriseModel{ModelId: metadata[i].Id, DeploymentType: "cloud", Shared: i < 2, ProjectIds: []int{}}
		if i == 2 {
			profile.ProjectIds = []int{projects[1].Id}
		}
		_, err := model.SaveEnterpriseModel(users[0].Id, &profile)
		require.NoError(t, err)
	}
	engine := gin.New()
	routes := engine.Group("/api/enterprise/pools", middleware.UserAuth())
	routes.GET("", GetCreditPools)
	routes.GET("/options", GetCreditPoolOptions)
	routes.POST("", SaveCreditPool)
	routes.PUT("/:id", SaveCreditPool)
	routes.POST("/:id/archive", ArchiveCreditPool)
	routes.GET("/:id/history", GetCreditPoolHistory)
	input := model.CreditPoolInput{Code: "SHARED_CASH", Name: "Shared cash", SupplierAccountId: accounts[0].Id, Kind: "cash", Unit: "CNY", Enabled: new(true), ProjectIds: []int{projects[0].Id, projects[1].Id}, ModelIds: []int{metadata[0].Id, metadata[1].Id}, ChannelIds: []int{channels[0].Id}, Reason: "Register purchased account balance"}
	encode := func(input any) string {
		t.Helper()
		data, err := common.Marshal(input)
		require.NoError(t, err)
		return string(data)
	}
	response := accessTokenRequest(engine, "POST", "/api/enterprise/pools", sessions[0], "", encode(input))
	require.Contains(t, response.Body.String(), `"success":true`)
	var created struct{ Data model.CreditPool }
	require.NoError(t, common.Unmarshal(response.Body.Bytes(), &created))
	shared := created.Data
	require.Positive(t, shared.Id)
	exclusive := input
	exclusive.Code, exclusive.Name, exclusive.Kind, exclusive.ProjectId = "EXCLUSIVE_GIFT", "Project gift", "gift", projects[0].Id
	exclusive.ProjectIds = []int{}
	_, dedicated, err := model.SaveCreditPool(users[0].Id, 0, exclusive)
	require.NoError(t, err)
	t.Run("repeat migration preserves procurement pools history and uniqueness", func(t *testing.T) {
		for range 2 {
			require.NoError(t, db.AutoMigrate(&model.CreditPool{}, &model.CreditPoolProject{}, &model.CreditPoolModel{}, &model.CreditPoolChannel{}, &model.CreditPoolRevision{}))
		}
		var existing model.SupplierAccount
		require.NoError(t, db.First(&existing, legacy.Id).Error)
		assert.Equal(t, legacy.Name, existing.Name)
		assert.Equal(t, legacy.Currency, existing.Currency)
		history, total, err := model.GetCreditPoolHistory(users[0].Id, shared.Id, 0, 10)
		require.NoError(t, err)
		require.Equal(t, int64(1), total)
		assert.Len(t, history[0].Configuration.Models, 2)
		assert.Len(t, history[0].Configuration.Projects, 2)
		var original model.CreditPool
		require.NoError(t, db.First(&original, shared.Id).Error)
		original.Id, original.Code = 0, "BYPASS_DUPLICATE"
		assert.Error(t, db.Create(&original).Error, "database uniqueness must also protect direct writes")
	})
	t.Run("one external balance has one identity despite model channel and project count", func(t *testing.T) {
		duplicate := input
		duplicate.Code = "DUPLICATE_CASH"
		duplicate.ProjectId = projects[0].Id
		duplicate.ProjectIds = []int{}
		_, _, err := model.SaveCreditPool(users[0].Id, 0, duplicate)
		assert.Error(t, err)
		invalid := exclusive
		invalid.Code = "USD_MISMATCH"
		invalid.Unit = "USD"
		_, _, err = model.SaveCreditPool(users[0].Id, 0, invalid)
		assert.Error(t, err)
		require.NoError(t, db.Model(&model.SupplierAccount{}).Where("id = ?", accounts[1].Id).Update("enabled", false).Error)
		disabledAccount := input
		disabledAccount.Code, disabledAccount.SupplierAccountId, disabledAccount.Unit = "DISABLED_ACCOUNT", accounts[1].Id, "USD"
		disabledAccount.ChannelIds = []int{}
		_, _, err = model.SaveCreditPool(users[0].Id, 0, disabledAccount)
		assert.Error(t, err)
		require.NoError(t, db.Model(&model.SupplierAccount{}).Where("id = ?", accounts[1].Id).Update("enabled", true).Error)
		token := input
		token.Code = "TOKEN_BATCH"
		token.Kind, token.Unit, token.ResourceRef = "token", "TOKEN", "BATCH_A"
		_, first, err := model.SaveCreditPool(users[0].Id, 0, token)
		require.NoError(t, err)
		token.Code = "SAME_TOKEN_BATCH"
		_, _, err = model.SaveCreditPool(users[0].Id, 0, token)
		assert.Error(t, err)
		_, err = model.ArchiveCreditPool(users[0].Id, first.Id, "Retire unused resource package")
		require.NoError(t, err)
		_, _, err = model.SaveCreditPool(users[0].Id, 0, token)
		assert.Error(t, err, "archive must not release a real balance identity")
	})
	t.Run("current project scope controls listing metadata edits and global settings", func(t *testing.T) {
		response := accessTokenRequest(engine, "GET", "/api/enterprise/pools", sessions[1], "", "")
		require.Contains(t, response.Body.String(), `"success":true`)
		for _, secret := range []string{"private-upstream-key", "private-contract", "private-procurement-id", "Secret Project B"} {
			assert.NotContains(t, response.Body.String(), secret)
		}
		rows, err := model.GetCreditPools(users[1].Id, false)
		require.NoError(t, err)
		require.Len(t, rows, 2)
		assert.Empty(t, rows[0].ProjectIds)
		for _, row := range rows {
			assert.Empty(t, row.Projects)
			if row.ProjectId == 0 {
				assert.Empty(t, row.Models)
				assert.Empty(t, row.Channels)
				assert.False(t, row.CanManage)
			}
		}
		response = accessTokenRequest(engine, "GET", "/api/enterprise/pools/options", sessions[1], "", "")
		assert.NotContains(t, response.Body.String(), "secret-b-model")
		assert.NotContains(t, response.Body.String(), "Purchase B")
		assert.NotContains(t, response.Body.String(), "private-upstream-key")
		_, _, err = model.SaveCreditPool(users[1].Id, shared.Id, input)
		assert.Error(t, err)
		_, _, err = model.SaveCreditPool(users[1].Id, 0, input)
		assert.Error(t, err)
		_, _, err = model.SaveCreditPool(users[3].Id, shared.Id, input)
		assert.Error(t, err)
		legacyOptions, err := model.GetCreditPoolOptions(users[3].Id)
		require.NoError(t, err)
		assert.Empty(t, legacyOptions.Projects)
		assert.Empty(t, legacyOptions.Accounts)
		assert.Empty(t, legacyOptions.Models, "accounts without assigned projects must not receive model options")
		assert.Empty(t, legacyOptions.Channels)
		exclusive.Name = "Managed by project"
		exclusive.Reason = "Update project contact"
		_, _, err = model.SaveCreditPool(users[1].Id, dedicated.Id, exclusive)
		require.NoError(t, err)
		for _, change := range []model.CreditPoolInput{
			{Code: exclusive.Code, Name: exclusive.Name, SupplierAccountId: accounts[1].Id, ProjectId: exclusive.ProjectId, Kind: exclusive.Kind, Unit: exclusive.Unit, Enabled: new(true), ProjectIds: []int{}, ModelIds: exclusive.ModelIds, ChannelIds: exclusive.ChannelIds, Reason: "Forged purchase assignment"},
		} {
			_, _, err := model.SaveCreditPool(users[1].Id, dedicated.Id, change)
			assert.Error(t, err)
		}
		foreign := exclusive
		foreign.ModelIds = []int{metadata[2].Id}
		_, _, err = model.SaveCreditPool(users[1].Id, dedicated.Id, foreign)
		assert.Error(t, err)
		foreign = exclusive
		foreign.ChannelIds = []int{channels[1].Id}
		_, _, err = model.SaveCreditPool(users[1].Id, dedicated.Id, foreign)
		assert.Error(t, err)
		_, err = model.ArchiveCreditPool(users[2].Id, dedicated.Id, "Foreign project attempt")
		assert.Error(t, err)
		response = accessTokenRequest(engine, "PUT", fmt.Sprintf("/api/enterprise/pools/%d", dedicated.Id), sessions[2], "", encode(exclusive))
		assert.Equal(t, 403, response.Code)
		response = accessTokenRequest(engine, "GET", fmt.Sprintf("/api/enterprise/pools/%d/history", dedicated.Id), sessions[2], "", "")
		assert.Equal(t, 403, response.Code)
		response = accessTokenRequest(engine, "GET", "/api/enterprise/pools", "", "", "")
		assert.NotContains(t, response.Body.String(), `"success":true`)
	})
	t.Run("association revisions are atomic immutable snapshots with server provenance", func(t *testing.T) {
		revisions, total, err := model.GetCreditPoolHistory(users[1].Id, dedicated.Id, 0, 10)
		require.NoError(t, err)
		require.Equal(t, int64(2), total)
		assert.Equal(t, "Project gift", revisions[1].Configuration.Name)
		assert.Equal(t, users[1].Id, revisions[0].ActorId)
		assert.NotZero(t, revisions[0].EffectiveAt)
		failed := exclusive
		failed.Name = "must rollback"
		failed.ModelIds = []int{}
		failed.ChannelIds = []int{}
		failed.Reason = "failed revision"
		injected := errors.New("revision storage unavailable")
		require.NoError(t, db.Callback().Create().Before("gorm:create").Register("test:pool_revision_failure", func(tx *gorm.DB) {
			if tx.Statement.Table == "credit_pool_revisions" {
				tx.AddError(injected)
			}
		}))
		_, _, err = model.SaveCreditPool(users[1].Id, dedicated.Id, failed)
		assert.ErrorIs(t, err, injected)
		require.NoError(t, db.Callback().Create().Remove("test:pool_revision_failure"))
		rows, err := model.GetCreditPools(users[1].Id, false)
		require.NoError(t, err)
		for _, row := range rows {
			if row.Id == dedicated.Id {
				assert.Equal(t, exclusive.Name, row.Name)
				assert.Len(t, row.Models, 2)
				assert.Len(t, row.Channels, 1)
			}
		}
		_, _, err = model.GetCreditPoolHistory(users[1].Id, shared.Id, 0, 10)
		assert.Error(t, err)
	})
	t.Run("reference guards protect account project model and channel topology", func(t *testing.T) {
		_, err := model.DeleteSupplierAccount(users[0].Id, accounts[0].Id)
		assert.Error(t, err)
		account := accounts[0]
		account.ChannelIds = []int{}
		_, err = model.SaveSupplierAccount(users[0].Id, &account)
		assert.Error(t, err)
		account = accounts[0]
		account.Currency = "USD"
		_, err = model.SaveSupplierAccount(users[0].Id, &account)
		assert.Error(t, err)
		_, err = model.BatchDeleteChannels([]int{channels[0].Id, channels[1].Id})
		assert.Error(t, err)
		var count int64
		require.NoError(t, db.Model(&model.Channel{}).Count(&count).Error)
		assert.Equal(t, int64(2), count)
		assert.Error(t, channels[0].Delete())
		require.NoError(t, db.Model(&model.Channel{}).Where("id IN ?", []int{channels[0].Id, channels[1].Id}).Update("status", common.ChannelStatusManuallyDisabled).Error)
		_, err = model.DeleteDisabledChannel()
		assert.Error(t, err)
		_, err = model.DeleteChannelByStatus(common.ChannelStatusManuallyDisabled)
		assert.Error(t, err)
		require.NoError(t, db.Model(&model.Channel{}).Count(&count).Error)
		assert.Equal(t, int64(2), count, "bulk deletion must leave all channels intact when one is referenced")
		require.NoError(t, db.Model(&model.Channel{}).Where("id IN ?", []int{channels[0].Id, channels[1].Id}).Update("status", common.ChannelStatusEnabled).Error)
		_, err = model.SaveEnterpriseModel(users[0].Id, &model.EnterpriseModel{ModelId: metadata[0].Id, Shared: false, ProjectIds: []int{projects[0].Id}, DeploymentType: "cloud"})
		assert.Error(t, err)
		_, err = model.DeleteEnterpriseModel(users[0].Id, metadata[0].Id)
		assert.Error(t, err)
		orphan := model.Project{Code: "POOL_ORPHAN", Name: "Pool-only reference", DepartmentId: department.Id, Enabled: true}
		_, err = model.SaveProject(&orphan)
		require.NoError(t, err)
		extra := exclusive
		extra.Code = "POOL_ORPHAN_GIFT"
		extra.SupplierAccountId = accounts[1].Id
		extra.Unit = "USD"
		extra.ProjectId = orphan.Id
		extra.ChannelIds = []int{}
		extra.ModelIds = []int{}
		_, _, err = model.SaveCreditPool(users[0].Id, 0, extra)
		require.NoError(t, err)
		_, err = model.DeleteProjectForUser(users[0].Id, orphan.Id)
		assert.Error(t, err)
	})
	t.Run("simultaneous creation cannot duplicate an external balance", func(t *testing.T) {
		resource := input
		resource.Code = "CONCURRENT_TOKEN"
		resource.Kind, resource.Unit, resource.ResourceRef = "token", "TOKEN", "CONCURRENT"
		var wait sync.WaitGroup
		results := make(chan error, 2)
		for range 2 {
			wait.Go(func() { _, _, err := model.SaveCreditPool(users[0].Id, 0, resource); results <- err })
		}
		wait.Wait()
		close(results)
		successes := 0
		for err := range results {
			if err == nil {
				successes++
			}
		}
		assert.Equal(t, 1, successes)
	})
	t.Run("revocation and disabled accounts deny future management while archive preserves audit history", func(t *testing.T) {
		require.NoError(t, db.Where("user_id = ?", users[1].Id).Delete(&model.UserProject{}).Error)
		_, _, err := model.SaveCreditPool(users[1].Id, dedicated.Id, exclusive)
		assert.Error(t, err)
		rows, err := model.GetCreditPools(users[1].Id, false)
		require.NoError(t, err)
		assert.Empty(t, rows)
		_, err = model.ArchiveCreditPool(users[0].Id, dedicated.Id, "No longer used")
		require.NoError(t, err)
		history, total, err := model.GetCreditPoolHistory(users[0].Id, dedicated.Id, 0, 10)
		require.NoError(t, err)
		assert.Equal(t, int64(3), total)
		assert.Equal(t, "archive", history[0].Action)
		all, err := model.GetCreditPools(users[0].Id, true)
		require.NoError(t, err)
		found := false
		for _, row := range all {
			if row.Id == dedicated.Id {
				found = true
				assert.Positive(t, row.ArchivedTime)
			}
		}
		assert.True(t, found, "archived pool must remain available for history")
		var audits []model.AuditLog
		require.NoError(t, model.LOG_DB.Find(&audits).Error)
		encoded, err := common.Marshal(audits)
		require.NoError(t, err)
		assert.NotContains(t, string(encoded), "private-upstream-key")
		var user model.User
		require.NoError(t, db.First(&user, users[1].Id).Error)
		assert.Equal(t, 123456, user.Quota)
	})
}
