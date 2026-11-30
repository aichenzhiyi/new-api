package model

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"
	"gorm.io/gorm"
)

// Legacy installations/test fixtures without organization tables only contain
// personal credentials. Project credentials always require live membership.
func tokenAccessScope(tx *gorm.DB, userId int) (*gorm.DB, error) {
	query := tx.Model(&Token{})
	if !tx.Migrator().HasTable(&UserProject{}) {
		return query.Where("user_id = ? AND project_id = ?", userId, 0), nil
	}
	projects, root, err := ApplyProjectScope(tx, userId)
	if err != nil {
		return nil, err
	}
	if root {
		return query, nil
	}
	return query.Where("(project_id = ? AND user_id = ?) OR project_id IN (?)", 0, userId, projects.Select("id")), nil
}

func CountAccessibleTokens(userId int) (int64, error) {
	query, err := tokenAccessScope(DB, userId)
	if err != nil {
		return 0, err
	}
	var count int64
	err = query.Count(&count).Error
	return count, err
}

// SaveProjectToken serializes assignment with membership and project writes.
// The existing owner remains the funding account; project membership does not
// transfer the owner's wallet, quota-query privilege or selectable groups.
func SaveProjectToken(actorId int, token *Token, projectId *int, creating bool) error {
	if !DB.Migrator().HasTable(&UserProject{}) && token.ProjectId == 0 && (projectId == nil || *projectId == 0) {
		if token.UserId != actorId {
			return ErrProjectAccessDenied
		}
		if creating {
			return token.Insert()
		}
		return token.Update()
	}
	return organizationTransaction(func(tx *gorm.DB) error {
		previousProjectId := token.ProjectId
		if !creating {
			query, err := tokenAccessScope(tx, actorId)
			if err != nil {
				return err
			}
			var saved Token
			if err := lockForUpdate(query).Where("id = ?", token.Id).First(&saved).Error; err != nil {
				return ErrProjectAccessDenied
			}
			token.ProjectId = saved.ProjectId
			token.UserId, token.Key = saved.UserId, saved.Key
			previousProjectId = saved.ProjectId
			if saved.UserId != actorId {
				// Shared managers may manage credentials, but must not move them
				// to their personal namespace or enable owner-wallet inspection.
				if projectId != nil && *projectId == 0 {
					return common.NewMessage("Only the credential owner can detach a project credential")
				}
				if token.AllowUserQuotaQuery != saved.AllowUserQuotaQuery && token.AllowUserQuotaQuery {
					return common.NewMessage("Only the credential owner can enable wallet queries")
				}
				if token.Group != saved.Group || token.AutoGroups != saved.AutoGroups {
					return common.NewMessage("Only the credential owner can change routing groups")
				}
			}
		} else {
			token.UserId = actorId
		}
		if projectId != nil {
			token.ProjectId = *projectId
		}
		if token.ProjectId < 0 {
			return common.NewMessage("Invalid parameters")
		}
		if token.ProjectId > 0 {
			token.AllowUserQuotaQuery = false
			query, _, err := ApplyProjectScope(tx, actorId)
			if err != nil {
				return err
			}
			var project Project
			if err := query.Where("id = ?", token.ProjectId).First(&project).Error; err != nil {
				return ErrProjectAccessDenied
			}
			if !project.Enabled && (creating || previousProjectId != token.ProjectId) {
				return common.NewMessage("Enable the project before assigning credentials")
			}
			// A project credential must also be usable by its funding owner.
			ownerScope, _, err := ApplyProjectScope(tx, token.UserId)
			if err != nil {
				return err
			}
			var count int64
			if err := ownerScope.Where("id = ?", token.ProjectId).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return common.NewMessage("The credential owner must belong to the selected project")
			}
		}
		if creating {
			return tx.Create(token).Error
		}
		if err := invalidateTokenCacheForMutation(token.Key); err != nil {
			return err
		}
		return token.updateWithDB(tx)
	})
}

func DeleteProjectTokens(actorId int, ids []int) (int, error) {
	if len(ids) == 0 {
		return 0, common.NewMessage("Token IDs cannot be empty")
	}
	deleted := 0
	err := organizationTransaction(func(tx *gorm.DB) error {
		query, err := tokenAccessScope(tx, actorId)
		if err != nil {
			return err
		}
		var tokens []Token
		if err := lockForUpdate(query).Where("id IN ?", ids).Find(&tokens).Error; err != nil {
			return err
		}
		if len(tokens) == 0 {
			return ErrProjectAccessDenied
		}
		if err := invalidateTokensCache(tokens); err != nil {
			return err
		}
		allowed := make([]int, 0, len(tokens))
		for _, token := range tokens {
			allowed = append(allowed, token.Id)
		}
		result := tx.Where("id IN ?", allowed).Delete(&Token{})
		deleted = int(result.RowsAffected)
		return result.Error
	})
	return deleted, err
}

func ResolveTokenAttribution(tokenId, userId int, key string, readOnly ...bool) (types.RequestAttribution, error) {
	result := types.RequestAttribution{AttributionVersion: 1}
	var token Token
	if err := DB.Select("id", "user_id", "project_id", "key", "status", "expired_time").First(&token, tokenId).Error; err != nil {
		return result, err
	}
	unavailable := token.Status != common.TokenStatusEnabled || (token.ExpiredTime != -1 && token.ExpiredTime < common.GetTimestamp())
	if len(readOnly) > 0 && readOnly[0] {
		unavailable = token.Status == common.TokenStatusDisabled
	}
	if token.UserId != userId || token.Key != key || unavailable {
		return result, ErrProjectAccessDenied
	}
	if token.ProjectId == 0 {
		return result, nil
	}
	project, err := GetProjectForUser(userId, token.ProjectId)
	if err != nil {
		return result, err
	}
	if !project.Enabled {
		return result, ErrProjectAccessDenied
	}
	result.ProjectId, result.ProjectCode, result.ProjectName = project.Id, project.Code, project.Name
	result.DepartmentId = project.DepartmentId
	visited := map[int]bool{}
	for id := project.DepartmentId; id > 0; {
		if visited[id] {
			return result, ErrProjectAccessDenied
		}
		visited[id] = true
		var department Department
		if err := DB.First(&department, id).Error; err != nil {
			return result, err
		}
		if !department.Enabled {
			return result, ErrProjectAccessDenied
		}
		if id == project.DepartmentId {
			result.DepartmentCode, result.DepartmentName = department.Code, department.Name
		}
		id = department.ParentId
	}
	return result, nil
}

func RotateProjectToken(actorId, tokenId int) error {
	key, err := common.GenerateKey()
	if err != nil {
		return err
	}
	return organizationTransaction(func(tx *gorm.DB) error {
		query, err := tokenAccessScope(tx, actorId)
		if err != nil {
			return err
		}
		var token Token
		if err := lockForUpdate(query).Where("id = ?", tokenId).First(&token).Error; err != nil {
			return ErrProjectAccessDenied
		}
		if err := invalidateTokenCacheForMutation(token.Key); err != nil {
			return err
		}
		return tx.Model(&Token{}).Where("id = ?", tokenId).Update("key", key).Error
	})
}

// ProjectModelAllowed uses the same metadata matching precedence as the model
// catalog. Model mappings and vendor-specific names never widen project access.
func ProjectModelAllowed(projectId int, name string) (bool, error) {
	allowed, err := ProjectModelAccess(projectId, []string{name})
	return allowed[name], err
}

func ProjectModelAccess(projectId int, names []string) (map[string]bool, error) {
	allowed := make(map[string]bool, len(names))
	if projectId == 0 {
		for _, name := range names {
			allowed[name] = true
		}
		return allowed, nil
	}
	var metadata []Model
	if err := DB.Order("id").Find(&metadata).Error; err != nil {
		return nil, err
	}
	resolved := resolveModelMetadata(metadata, names)
	var profiles []EnterpriseModel
	if err := DB.Where("shared = ? OR model_id IN (?)", true, DB.Model(&EnterpriseModelProject{}).Select("model_id").Where("project_id = ?", projectId)).Find(&profiles).Error; err != nil {
		return nil, err
	}
	visible := make(map[int]bool, len(profiles))
	for _, profile := range profiles {
		visible[profile.ModelId] = true
	}
	for _, name := range names {
		if entry := resolved[name]; entry != nil {
			allowed[name] = visible[entry.Id]
		}
	}
	return allowed, nil
}

func CaptureChannelAttribution(snapshot types.RequestAttribution, channelId int) (types.RequestAttribution, error) {
	snapshot.ActualChannelId = channelId
	snapshot.SupplierAccountId, snapshot.SupplierAccountName, snapshot.ProcurementCurrency = 0, "", ""
	var channel Channel
	if err := DB.Select("id", "supplier_account_id").First(&channel, channelId).Error; err != nil {
		return snapshot, err
	}
	if channel.SupplierAccountId == 0 {
		return snapshot, nil
	}
	var account SupplierAccount
	if err := DB.Select("id", "name", "currency").First(&account, channel.SupplierAccountId).Error; err != nil {
		return snapshot, err
	}
	snapshot.SupplierAccountId, snapshot.SupplierAccountName, snapshot.ProcurementCurrency = account.Id, account.Name, account.Currency
	return snapshot, nil
}
