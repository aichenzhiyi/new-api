package model

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// CreditPool identifies one external balance, independently of user wallets.
// Identity is immutable; lifecycle and association changes append revisions.
type CreditPool struct {
	Id                int                       `json:"id" gorm:"comment:额度池主键"`
	Code              string                    `json:"code" gorm:"size:32;not null;uniqueIndex;comment:额度池唯一编码，归档后仍保留"`
	Name              string                    `json:"name" gorm:"size:128;not null;comment:额度池展示名称"`
	SupplierAccountId int                       `json:"supplier_account_id" gorm:"not null;index;comment:对应采购账户ID，创建后不可更改"`
	ProjectId         int                       `json:"project_id" gorm:"not null;index;comment:专属项目ID，0为跨项目共享，创建后不可更改"`
	Kind              string                    `json:"kind" gorm:"size:16;not null;comment:cash现金，gift赠送金，token资源包"`
	Unit              string                    `json:"unit" gorm:"size:8;not null;comment:现金或赠送金使用账户币种，资源包使用TOKEN"`
	ResourceRef       string                    `json:"resource_ref" gorm:"size:64;not null;comment:Token资源包唯一采购批次标识，现金及赠送金为空"`
	IdentityKey       string                    `json:"-" gorm:"size:64;not null;uniqueIndex;comment:账户类别单位和资源标识的SHA256，防止重复建账"`
	Owner             string                    `json:"owner" gorm:"size:64;not null;comment:额度池业务负责人"`
	Description       string                    `json:"description" gorm:"size:255;not null;comment:用途说明，禁止存储密钥"`
	Enabled           bool                      `json:"enabled" gorm:"not null;comment:台账启停，不改变网关路由或扣费"`
	CreatedTime       int64                     `json:"created_time" gorm:"not null;comment:创建时间，Unix秒"`
	UpdatedTime       int64                     `json:"updated_time" gorm:"not null;comment:当前配置生效时间，Unix秒"`
	ArchivedTime      int64                     `json:"archived_time" gorm:"not null;default:0;index;comment:归档时间，0表示未归档，保留历史和唯一身份"`
	ProjectIds        []int                     `json:"project_ids" gorm:"-"`
	Projects          []CreditPoolProjectOption `json:"projects" gorm:"-"`
	Models            []CreditPoolModel         `json:"models" gorm:"-"`
	Channels          []CreditPoolChannel       `json:"channels" gorm:"-"`
	AccountName       string                    `json:"account_name" gorm:"-"`
	ProjectCode       string                    `json:"project_code" gorm:"-"`
	ProjectName       string                    `json:"project_name" gorm:"-"`
	CanManage         bool                      `json:"can_manage" gorm:"-"`
}

type CreditPoolProject struct {
	PoolId    int `gorm:"primaryKey;autoIncrement:false;comment:共享额度池ID"`
	ProjectId int `gorm:"primaryKey;autoIncrement:false;index;comment:允许查看共享池的项目ID，不授予修改权限"`
}
type CreditPoolModel struct {
	PoolId    int    `json:"-" gorm:"primaryKey;autoIncrement:false;comment:额度池ID"`
	ModelId   int    `json:"model_id" gorm:"primaryKey;autoIncrement:false;index;comment:关联模型目录ID"`
	ModelName string `json:"model_name" gorm:"size:255;not null;comment:关联生效时模型名称快照"`
}
type CreditPoolChannel struct {
	PoolId      int    `json:"-" gorm:"primaryKey;autoIncrement:false;comment:额度池ID"`
	ChannelId   int    `json:"channel_id" gorm:"primaryKey;autoIncrement:false;index;comment:实际采购账户内的渠道ID"`
	ChannelName string `json:"channel_name" gorm:"size:255;not null;comment:关联生效时渠道名称快照"`
}
type CreditPoolRevision struct {
	Id          int    `json:"id" gorm:"comment:配置历史主键，同时作为同秒变更排序依据"`
	PoolId      int    `json:"pool_id" gorm:"not null;index;comment:额度池ID"`
	ActorId     int    `json:"actor_id" gorm:"not null;comment:服务端确定的操作账号ID"`
	EffectiveAt int64  `json:"effective_at" gorm:"not null;index;comment:服务端配置生效时间，不允许回填历史"`
	Action      string `json:"action" gorm:"size:16;not null;comment:create创建，update修改，archive归档"`
	Reason      string `json:"reason" gorm:"size:255;not null;comment:配置或关联变化原因"`
	Snapshot    string `json:"-" gorm:"type:text;not null;comment:该时点完整配置及关联快照JSON，不含凭据"`
}

type CreditPoolInput struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	SupplierAccountId int    `json:"supplier_account_id"`
	ProjectId         int    `json:"project_id"`
	Kind              string `json:"kind"`
	Unit              string `json:"unit"`
	ResourceRef       string `json:"resource_ref"`
	Owner             string `json:"owner"`
	Description       string `json:"description"`
	Enabled           *bool  `json:"enabled"`
	ProjectIds        []int  `json:"project_ids"`
	ModelIds          []int  `json:"model_ids"`
	ChannelIds        []int  `json:"channel_ids"`
	Reason            string `json:"reason"`
}

func creditPoolScope(tx *gorm.DB, actorId int) (*gorm.DB, bool, error) {
	projects, root, err := ApplyProjectScope(tx, actorId)
	if err != nil {
		return nil, false, err
	}
	query := tx.Model(&CreditPool{})
	if root {
		return query, true, nil
	}
	var ids []int
	if err := projects.Pluck("id", &ids).Error; err != nil {
		return nil, false, err
	}
	return query.Where("project_id IN ? OR (project_id = ? AND id IN (?))", ids, 0, tx.Model(&CreditPoolProject{}).Select("pool_id").Where("project_id IN ?", ids)), false, nil
}

func loadCreditPool(tx *gorm.DB, pool *CreditPool) error {
	pool.ProjectIds = make([]int, 0)
	pool.Projects = make([]CreditPoolProjectOption, 0)
	pool.Models = make([]CreditPoolModel, 0)
	pool.Channels = make([]CreditPoolChannel, 0)
	if err := tx.Model(&CreditPoolProject{}).Where("pool_id = ?", pool.Id).Order("project_id").Pluck("project_id", &pool.ProjectIds).Error; err != nil {
		return err
	}
	if len(pool.ProjectIds) > 0 {
		if err := tx.Model(&Project{}).Select("id", "code", "name", "enabled").Where("id IN ?", pool.ProjectIds).Order("id").Scan(&pool.Projects).Error; err != nil {
			return err
		}
	}
	if err := tx.Where("pool_id = ?", pool.Id).Order("model_id").Find(&pool.Models).Error; err != nil {
		return err
	}
	if err := tx.Where("pool_id = ?", pool.Id).Order("channel_id").Find(&pool.Channels).Error; err != nil {
		return err
	}
	var account SupplierAccount
	if err := tx.Select("id", "name").First(&account, pool.SupplierAccountId).Error; err != nil {
		return err
	}
	pool.AccountName = account.Name
	if pool.ProjectId > 0 {
		var project Project
		if err := tx.Select("id", "code", "name").First(&project, pool.ProjectId).Error; err != nil {
			return err
		}
		pool.ProjectName, pool.ProjectCode = project.Name, project.Code
	}
	return nil
}

func GetCreditPools(actorId int, includeArchived bool) ([]CreditPool, error) {
	query, root, err := creditPoolScope(DB, actorId)
	if err != nil {
		return nil, err
	}
	rows := make([]CreditPool, 0)
	if !includeArchived {
		query = query.Where("archived_time = ?", 0)
	}
	if err := query.Order("code").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		if err := loadCreditPool(DB, &rows[i]); err != nil {
			return nil, err
		}
		rows[i].CanManage = rows[i].ArchivedTime == 0 && (root || rows[i].ProjectId > 0)
		if !root {
			rows[i].ProjectIds = []int{}
			rows[i].Projects = []CreditPoolProjectOption{}
			// Shared-pool assignments may span other projects. Their topology
			// is maintained globally; project viewers receive only safe pool facts.
			if rows[i].ProjectId == 0 {
				rows[i].Models = []CreditPoolModel{}
				rows[i].Channels = []CreditPoolChannel{}
			}
		}
	}
	return rows, nil
}

func SaveCreditPool(actorId, id int, input CreditPoolInput) (*CreditPool, *CreditPool, error) {
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	input.Unit = strings.ToUpper(strings.TrimSpace(input.Unit))
	input.ResourceRef = strings.ToUpper(strings.TrimSpace(input.ResourceRef))
	input.Owner = strings.TrimSpace(input.Owner)
	input.Description = strings.TrimSpace(input.Description)
	input.Reason = strings.TrimSpace(input.Reason)
	if id < 0 || !departmentCodePattern.MatchString(input.Code) || input.Name == "" || input.SupplierAccountId < 1 || input.ProjectId < 0 || input.Enabled == nil || input.Reason == "" || input.ModelIds == nil || input.ChannelIds == nil || input.ProjectIds == nil {
		return nil, nil, common.NewMessage("Invalid parameters")
	}
	for _, field := range []struct {
		value string
		max   int
	}{{input.Name, 128}, {input.Owner, 64}, {input.Description, 255}, {input.Reason, 255}} {
		if utf8.RuneCountInString(field.value) > field.max {
			return nil, nil, common.NewMessage("Invalid parameters")
		}
	}
	for _, ids := range []*[]int{&input.ModelIds, &input.ChannelIds, &input.ProjectIds} {
		if len(*ids) > 1000 {
			return nil, nil, common.NewMessage("Invalid parameters")
		}
		*ids = slices.Clone(*ids)
		slices.Sort(*ids)
		*ids = slices.Compact(*ids)
		if len(*ids) > 0 && (*ids)[0] < 1 {
			return nil, nil, common.NewMessage("Invalid parameters")
		}
	}
	if !slices.Contains([]string{"cash", "gift", "token"}, input.Kind) || (input.Kind == "token" && (input.Unit != "TOKEN" || input.ResourceRef == "" || len(input.ResourceRef) > 64)) || (input.Kind != "token" && input.ResourceRef != "") || (input.ProjectId > 0 && len(input.ProjectIds) > 0) {
		return nil, nil, common.NewMessage("Invalid parameters")
	}
	var before *CreditPool
	var pool CreditPool
	err := metadataTransaction(func(tx *gorm.DB) error {
		// Serialize against live user grants/revocation before reading scope.
		var actor User
		if err := lockForUpdate(tx).Select("id").First(&actor, actorId).Error; err != nil {
			return ErrProjectAccessDenied
		}
		scope, root, err := creditPoolScope(tx, actorId)
		if err != nil {
			return err
		}
		if id == 0 && !root {
			return ErrEnterpriseAccessDenied
		}
		if id > 0 {
			if err := scope.Where("id = ? AND archived_time = ?", id, 0).First(&pool).Error; err != nil {
				return ErrProjectAccessDenied
			}
			if !root && pool.ProjectId == 0 {
				return ErrEnterpriseAccessDenied
			}
			if err := loadCreditPool(tx, &pool); err != nil {
				return err
			}
			old := pool
			before = &old
			if pool.SupplierAccountId != input.SupplierAccountId || pool.ProjectId != input.ProjectId || pool.Kind != input.Kind || pool.Unit != input.Unit || pool.ResourceRef != input.ResourceRef {
				return common.NewMessage("Pool account, ownership, kind and unit cannot be changed after creation")
			}
			pool.CreatedTime = before.CreatedTime
		}
		projectIds := slices.Clone(input.ProjectIds)
		if input.ProjectId > 0 {
			projectIds = []int{input.ProjectId}
		}
		if !root {
			projectScope, _, err := ApplyProjectScope(tx, actorId)
			if err != nil {
				return err
			}
			var project Project
			if err := projectScope.Where("id = ?", input.ProjectId).First(&project).Error; err != nil {
				return ErrProjectAccessDenied
			}
		}
		var projects []Project
		if len(projectIds) > 0 {
			if err := lockForUpdate(tx).Where("id IN ?", projectIds).Order("id").Find(&projects).Error; err != nil {
				return err
			}
			if len(projects) != len(projectIds) {
				return common.NewMessage("Selected project does not exist")
			}
			for _, project := range projects {
				if !project.Enabled && (before == nil || !slices.Contains(append(slices.Clone(before.ProjectIds), before.ProjectId), project.Id)) {
					return common.NewMessage("Enable the project before assigning it")
				}
			}
		}
		var account SupplierAccount
		if err := lockForUpdate(tx).Select("id", "name", "currency", "enabled").First(&account, input.SupplierAccountId).Error; err != nil {
			return common.NewMessage("Record does not exist")
		}
		if before == nil && !account.Enabled {
			return common.NewMessage("Enable the procurement account before creating a pool")
		}
		if input.Kind != "token" && input.Unit != account.Currency {
			return common.NewMessage("Monetary pool units must match the procurement account currency")
		}
		identity := fmt.Sprintf("%d/%s/%s/%s", input.SupplierAccountId, input.Kind, input.Unit, input.ResourceRef)
		digest := sha256.Sum256([]byte(identity))
		identityKey := fmt.Sprintf("%x", digest)
		var duplicates int64
		if err := tx.Model(&CreditPool{}).Where("(identity_key = ? OR code = ?) AND id <> ?", identityKey, input.Code, id).Count(&duplicates).Error; err != nil {
			return err
		}
		if duplicates > 0 {
			return common.NewMessage("This external balance or pool code is already registered, including archived pools")
		}
		var models []Model
		if len(input.ModelIds) > 0 {
			if err := tx.Select("id", "model_name", "name_rule").Where("id IN ?", input.ModelIds).Find(&models).Error; err != nil {
				return err
			}
			if len(models) != len(input.ModelIds) {
				return common.NewMessage("Selected model does not exist")
			}
			for _, projectId := range projectIds {
				for _, entry := range models {
					var count int64
					if err := tx.Model(&EnterpriseModel{}).Where("model_id = ? AND (shared = ? OR model_id IN (?))", entry.Id, true, tx.Model(&EnterpriseModelProject{}).Select("model_id").Where("project_id = ?", projectId)).Count(&count).Error; err != nil {
						return err
					}
					if count == 0 {
						return common.NewMessage("Pool models must be visible to every assigned project")
					}
				}
			}
		}
		var channels []Channel
		if len(input.ChannelIds) > 0 {
			if err := lockForUpdate(tx).Select("id", "name", "models", "supplier_account_id").Where("id IN ?", input.ChannelIds).Order("id").Find(&channels).Error; err != nil {
				return err
			}
			if len(channels) != len(input.ChannelIds) {
				return common.NewMessage("Selected channel does not exist")
			}
			for _, channel := range channels {
				if channel.SupplierAccountId != account.Id {
					return common.NewMessage("Pool channels must belong to the selected procurement account")
				}
				if len(models) == 0 {
					return common.NewMessage("Select pool models before linking channels")
				}
				matched := false
				for name := range strings.SplitSeq(channel.Models, ",") {
					for _, entry := range models {
						if entry.MatchesName(strings.TrimSpace(name)) {
							matched = true
						}
					}
				}
				if !matched {
					return common.NewMessage("Each pool channel must serve at least one selected model")
				}
			}
		}
		pool.Id, pool.Code, pool.Name = id, input.Code, input.Name
		pool.SupplierAccountId, pool.ProjectId, pool.Kind, pool.Unit, pool.ResourceRef, pool.IdentityKey = input.SupplierAccountId, input.ProjectId, input.Kind, input.Unit, input.ResourceRef, identityKey
		pool.Owner, pool.Description, pool.Enabled, pool.UpdatedTime = input.Owner, input.Description, *input.Enabled, common.GetTimestamp()
		if before == nil {
			pool.CreatedTime = pool.UpdatedTime
			if err := tx.Create(&pool).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&CreditPool{}).Where("id = ?", id).Select("code", "name", "owner", "description", "enabled", "updated_time").Updates(&pool).Error; err != nil {
				return err
			}
		}
		for _, relation := range []any{&CreditPoolProject{}, &CreditPoolModel{}, &CreditPoolChannel{}} {
			if err := tx.Where("pool_id = ?", pool.Id).Delete(relation).Error; err != nil {
				return err
			}
		}
		for _, projectId := range input.ProjectIds {
			if err := tx.Create(&CreditPoolProject{PoolId: pool.Id, ProjectId: projectId}).Error; err != nil {
				return err
			}
		}
		for _, entry := range models {
			if err := tx.Create(&CreditPoolModel{PoolId: pool.Id, ModelId: entry.Id, ModelName: entry.ModelName}).Error; err != nil {
				return err
			}
		}
		for _, channel := range channels {
			if err := tx.Create(&CreditPoolChannel{PoolId: pool.Id, ChannelId: channel.Id, ChannelName: channel.Name}).Error; err != nil {
				return err
			}
		}
		if err := loadCreditPool(tx, &pool); err != nil {
			return err
		}
		snapshot, err := common.Marshal(pool)
		if err != nil {
			return err
		}
		action := "update"
		if before == nil {
			action = "create"
		}
		return tx.Create(&CreditPoolRevision{PoolId: pool.Id, ActorId: actorId, EffectiveAt: pool.UpdatedTime, Reason: input.Reason, Action: action, Snapshot: string(snapshot)}).Error
	})
	return before, &pool, err
}

func ArchiveCreditPool(actorId, id int, reason string) (*CreditPool, error) {
	reason = strings.TrimSpace(reason)
	if id < 1 || reason == "" || utf8.RuneCountInString(reason) > 255 {
		return nil, common.NewMessage("Invalid parameters")
	}
	var pool CreditPool
	err := metadataTransaction(func(tx *gorm.DB) error {
		var actor User
		if err := lockForUpdate(tx).Select("id").First(&actor, actorId).Error; err != nil {
			return ErrProjectAccessDenied
		}
		query, root, err := creditPoolScope(tx, actorId)
		if err != nil {
			return err
		}
		if err := lockForUpdate(query).Where("id = ? AND archived_time = ?", id, 0).First(&pool).Error; err != nil {
			return ErrProjectAccessDenied
		}
		if !root && pool.ProjectId == 0 {
			return ErrEnterpriseAccessDenied
		}
		if err := loadCreditPool(tx, &pool); err != nil {
			return err
		}
		pool.ArchivedTime, pool.UpdatedTime, pool.Enabled = common.GetTimestamp(), common.GetTimestamp(), false
		if err := tx.Model(&CreditPool{}).Where("id = ?", id).Select("archived_time", "updated_time", "enabled").Updates(&pool).Error; err != nil {
			return err
		}
		snapshot, err := common.Marshal(pool)
		if err != nil {
			return err
		}
		if err := tx.Create(&CreditPoolRevision{PoolId: id, ActorId: actorId, EffectiveAt: pool.UpdatedTime, Action: "archive", Reason: reason, Snapshot: string(snapshot)}).Error; err != nil {
			return err
		}
		for _, relation := range []any{&CreditPoolProject{}, &CreditPoolModel{}, &CreditPoolChannel{}} {
			if err := tx.Where("pool_id = ?", id).Delete(relation).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return &pool, err
}

type CreditPoolHistory struct {
	CreditPoolRevision
	Configuration CreditPool `json:"configuration"`
}

func GetCreditPoolHistory(actorId, id, offset, limit int) ([]CreditPoolHistory, int64, error) {
	if id < 1 || offset < 0 || limit < 1 || limit > 100 {
		return nil, 0, common.NewMessage("Invalid parameters")
	}
	query, root, err := creditPoolScope(DB, actorId)
	if err != nil {
		return nil, 0, err
	}
	var pool CreditPool
	if err := query.Where("id = ?", id).First(&pool).Error; err != nil {
		return nil, 0, ErrProjectAccessDenied
	}
	if !root && pool.ProjectId == 0 {
		return nil, 0, ErrEnterpriseAccessDenied
	}
	rows := make([]CreditPoolRevision, 0)
	var total int64
	if err := DB.Model(&CreditPoolRevision{}).Where("pool_id = ?", id).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := DB.Where("pool_id = ?", id).Order("id DESC").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	result := make([]CreditPoolHistory, 0, len(rows))
	for _, row := range rows {
		var configuration CreditPool
		if err := common.UnmarshalJsonStr(row.Snapshot, &configuration); err != nil {
			return nil, 0, err
		}
		result = append(result, CreditPoolHistory{CreditPoolRevision: row, Configuration: configuration})
	}
	return result, total, nil
}

// Used by procurement CRUD before any relation is removed or identity changes.
func validatePoolAccountChange(tx *gorm.DB, accountId int, identityChanged bool, channelIds []int) error {
	if !tx.Migrator().HasTable(&CreditPool{}) {
		return nil
	}
	var pools int64
	if err := tx.Model(&CreditPool{}).Where("supplier_account_id = ?", accountId).Count(&pools).Error; err != nil {
		return err
	}
	if pools > 0 && identityChanged {
		return common.NewMessage("Procurement accounts referenced by pools cannot be deleted or change vendor or currency")
	}
	query := tx.Model(&CreditPoolChannel{}).Where("pool_id IN (?)", tx.Model(&CreditPool{}).Select("id").Where("supplier_account_id = ? AND archived_time = ?", accountId, 0))
	if len(channelIds) > 0 {
		query = query.Where("channel_id NOT IN ?", channelIds)
	}
	var references int64
	if err := query.Count(&references).Error; err != nil {
		return err
	}
	if references > 0 {
		return common.NewMessage("Unlink pool channels before changing procurement account associations")
	}
	return nil
}

type CreditPoolAccountOption struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Enabled  bool   `json:"enabled"`
}
type CreditPoolModelOption struct {
	Id        int    `json:"id"`
	ModelName string `json:"model_name"`
	NameRule  int    `json:"-"`
}
type CreditPoolProjectOption struct {
	Id      int    `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}
type CreditPoolOptions struct {
	CanCreate bool                      `json:"can_create"`
	Accounts  []CreditPoolAccountOption `json:"accounts"`
	Models    []CreditPoolModelOption   `json:"models"`
	Channels  []EnterpriseChannel       `json:"channels"`
	Projects  []CreditPoolProjectOption `json:"projects"`
}

func GetCreditPoolOptions(actorId int) (*CreditPoolOptions, error) {
	projects, root, err := ApplyProjectScope(DB, actorId)
	if err != nil {
		return nil, err
	}
	result := &CreditPoolOptions{CanCreate: root, Accounts: make([]CreditPoolAccountOption, 0), Models: make([]CreditPoolModelOption, 0), Channels: make([]EnterpriseChannel, 0), Projects: make([]CreditPoolProjectOption, 0)}
	if err := projects.Select("id", "code", "name", "enabled").Order("code").Scan(&result.Projects).Error; err != nil {
		return nil, err
	}
	if !root && len(result.Projects) == 0 {
		return result, nil
	}
	accountQuery := DB.Model(&SupplierAccount{})
	modelQuery := DB.Model(&Model{})
	if !root {
		ids := make([]int, 0, len(result.Projects))
		for _, project := range result.Projects {
			ids = append(ids, project.Id)
		}
		accountQuery = accountQuery.Where("id IN (?)", DB.Model(&CreditPool{}).Select("supplier_account_id").Where("project_id IN ? AND archived_time = ?", ids, 0))
		modelQuery = modelQuery.Where("id IN (?)", DB.Model(&EnterpriseModel{}).Select("model_id").Where("shared = ? OR model_id IN (?)", true, DB.Model(&EnterpriseModelProject{}).Select("model_id").Where("project_id IN ?", ids)))
	}
	if err := accountQuery.Select("id", "name", "currency", "enabled").Order("id").Scan(&result.Accounts).Error; err != nil {
		return nil, err
	}
	if err := modelQuery.Select("id", "model_name", "name_rule").Order("model_name").Scan(&result.Models).Error; err != nil {
		return nil, err
	}
	accountIds := make([]int, 0, len(result.Accounts))
	for _, account := range result.Accounts {
		accountIds = append(accountIds, account.Id)
	}
	var channels []EnterpriseChannel
	if err := DB.Model(&Channel{}).Select("id", "name", "status", "models", "supplier_account_id").Where("supplier_account_id IN ?", accountIds).Order("id").Scan(&channels).Error; err != nil {
		return nil, err
	}
	for _, channel := range channels {
		allowed := root
		if !allowed {
			for name := range strings.SplitSeq(channel.Models, ",") {
				for _, entry := range result.Models {
					metadata := Model{ModelName: entry.ModelName, NameRule: entry.NameRule}
					if metadata.MatchesName(strings.TrimSpace(name)) {
						allowed = true
					}
				}
			}
		}
		if allowed {
			result.Channels = append(result.Channels, channel)
		}
	}
	return result, nil
}

func validatePoolModelReferences(tx *gorm.DB, ids []int) error {
	if !tx.Migrator().HasTable(&CreditPoolModel{}) {
		return nil
	}
	var references int64
	if err := tx.Model(&CreditPoolModel{}).Where("model_id IN ?", ids).Count(&references).Error; err != nil {
		return err
	}
	if references > 0 {
		return common.NewMessage("Unlink credit pool models before changing model visibility or deleting models")
	}
	return nil
}

// The channel rows are locked by deletion and pool assignment before this read.
func validatePoolChannelDeletion(tx *gorm.DB, ids []int) error {
	if !tx.Migrator().HasTable(&CreditPoolChannel{}) {
		return nil
	}
	var references []CreditPoolChannel
	if err := lockForUpdate(tx).Where("channel_id IN ?", ids).Limit(1).Find(&references).Error; err != nil {
		return err
	}
	if len(references) > 0 {
		return common.NewMessage("Unlink credit pool channels before deleting channels")
	}
	return nil
}
