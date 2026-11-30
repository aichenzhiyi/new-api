package model

import (
	"errors"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// QuotaData 柱状图数据
type QuotaData struct {
	types.RequestAttribution `gorm:"embedded"`
	PromptTokens             int64  `json:"prompt_tokens" gorm:"not null;default:0;comment:输入Token汇总，不包含额外累加的缓存Token"`
	CompletionTokens         int64  `json:"completion_tokens" gorm:"not null;default:0;comment:输出Token汇总"`
	BreakdownKnownCount      int64  `json:"breakdown_known_count" gorm:"not null;default:0;comment:已采集输入输出分类的消费记录数，历史为0"`
	Id                       int    `json:"id"`
	UserID                   int    `json:"user_id" gorm:"index"`
	Username                 string `json:"username" gorm:"index:idx_qdt_model_user_name,priority:2;size:64;default:''"`
	ModelName                string `json:"model_name" gorm:"index:idx_qdt_model_user_name,priority:1;size:64;default:''"`
	CreatedAt                int64  `json:"created_at" gorm:"bigint;index:idx_qdt_created_at,priority:2"`
	UseGroup                 string `json:"use_group" gorm:"index;size:64;default:''"`
	TokenID                  int    `json:"token_id" gorm:"index;default:0"`
	ChannelID                int    `json:"channel_id" gorm:"index;default:0"`
	NodeName                 string `json:"node_name" gorm:"index;size:64;default:''"`
	TokenUsed                int    `json:"token_used" gorm:"default:0"`
	Count                    int    `json:"count" gorm:"default:0"`
	Quota                    int    `json:"quota" gorm:"default:0"`
	CacheReadTokens          int64  `json:"cache_read_tokens" gorm:"default:0"`
	CacheCreationTokens      int64  `json:"cache_creation_tokens" gorm:"default:0"`
}

type QuotaDataLogParams struct {
	Attribution         types.RequestAttribution
	EventID             string
	PromptTokens        int64
	CompletionTokens    int64
	BreakdownKnown      bool
	UserID              int
	Username            string
	ModelName           string
	Quota               int
	CreatedAt           int64
	TokenUsed           int
	CacheReadTokens     int64
	CacheCreationTokens int64
	UseGroup            string
	TokenID             int
	ChannelID           int
	NodeName            string
}

func UpdateQuotaData() {
	for {
		if common.DataExportEnabled {
			common.SysLog(common.LogText("updating dashboard data..."))
			SaveQuotaDataCache()
		}
		time.Sleep(time.Duration(common.DataExportInterval) * time.Minute)
	}
}

var CacheQuotaData = make(map[string]*QuotaData)
var CacheQuotaDataLock = sync.Mutex{}

func logQuotaDataCache(quotaData *QuotaData) {
	key := quotaDataBucketKey(quotaData)
	count := quotaData.Count
	quota := quotaData.Quota
	tokenUsed := quotaData.TokenUsed
	cachedQuotaData, ok := CacheQuotaData[key]
	if ok {
		cachedQuotaData.Count += count
		cachedQuotaData.Quota += quota
		cachedQuotaData.TokenUsed += tokenUsed
		cachedQuotaData.CacheReadTokens += quotaData.CacheReadTokens
		cachedQuotaData.CacheCreationTokens += quotaData.CacheCreationTokens
		cachedQuotaData.PromptTokens += quotaData.PromptTokens
		cachedQuotaData.CompletionTokens += quotaData.CompletionTokens
		cachedQuotaData.BreakdownKnownCount += quotaData.BreakdownKnownCount
		quotaData = cachedQuotaData
	}
	CacheQuotaData[key] = quotaData
}

func quotaDataBucketKey(quotaData *QuotaData) string {
	identity, _ := common.Marshal(struct {
		Attribution         types.RequestAttribution
		UserID              int
		Username, ModelName string
		CreatedAt           int64
		UseGroup            string
		TokenID, ChannelID  int
		NodeName            string
	}{quotaData.RequestAttribution, quotaData.UserID, quotaData.Username, quotaData.ModelName, quotaData.CreatedAt, quotaData.UseGroup, quotaData.TokenID, quotaData.ChannelID, quotaData.NodeName})
	return string(identity)
}

func LogQuotaData(params QuotaDataLogParams) {
	if params.EventID != "" {
		if _, err := EnqueueQuotaData(params); err != nil {
			common.SysError(common.LogText("failed to queue dashboard data: %s", err.Error()))
		}
		return
	}
	quotaData := params.hourlyBucket()
	CacheQuotaDataLock.Lock()
	defer CacheQuotaDataLock.Unlock()
	logQuotaDataCache(quotaData)
}

func (params QuotaDataLogParams) hourlyBucket() *QuotaData {
	// 只精确到小时
	createdAt := params.CreatedAt - (params.CreatedAt % 3600)
	quotaData := &QuotaData{
		RequestAttribution:  params.Attribution,
		PromptTokens:        params.PromptTokens,
		CompletionTokens:    params.CompletionTokens,
		UserID:              params.UserID,
		Username:            params.Username,
		ModelName:           params.ModelName,
		CreatedAt:           createdAt,
		UseGroup:            params.UseGroup,
		TokenID:             params.TokenID,
		ChannelID:           params.ChannelID,
		NodeName:            params.NodeName,
		Count:               1,
		Quota:               params.Quota,
		TokenUsed:           params.TokenUsed,
		CacheReadTokens:     max(0, params.CacheReadTokens),
		CacheCreationTokens: max(0, params.CacheCreationTokens),
	}

	if params.BreakdownKnown {
		quotaData.BreakdownKnownCount = 1
	}
	return quotaData
}

func SaveQuotaDataCache() {
	// Bound each transaction to 1,000 events, but drain several batches per
	// export tick so normal request volume does not build an avoidable backlog.
	for range 10 {
		if err := FlushQuotaDataCache(); err != nil {
			common.SysError(common.LogText("failed to save dashboard data: %s", err.Error()))
			return
		}
		if !DB.Migrator().HasTable(&QuotaDataEvent{}) {
			return
		}
		var pending []string
		if err := DB.Model(&QuotaDataEvent{}).Where("applied = ?", false).Limit(1).Pluck("event_id", &pending).Error; err != nil {
			common.SysError(common.LogText("failed to save dashboard data: %s", err.Error()))
			return
		}
		if len(pending) == 0 {
			return
		}
	}
}

// FlushQuotaDataCache commits bucket changes and delivery markers together.
// Failed writes retain both the durable events and the legacy memory cache.
func FlushQuotaDataCache() error {
	CacheQuotaDataLock.Lock()
	defer CacheQuotaDataLock.Unlock()
	err := DB.Transaction(func(tx *gorm.DB) error {
		anchor := Option{Key: "quota_data_flush_lock"}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&anchor).Error; err != nil {
			return err
		}
		if err := lockForUpdate(tx).Where(&Option{Key: anchor.Key}).First(&anchor).Error; err != nil {
			return err
		}
		var events []QuotaDataEvent
		if tx.Migrator().HasTable(&QuotaDataEvent{}) {
			if err := tx.Where("applied = ?", false).Order("created_at, event_id").Limit(1000).Find(&events).Error; err != nil {
				return err
			}
		}
		buckets := make([]*QuotaData, 0, len(CacheQuotaData)+len(events))
		for _, data := range CacheQuotaData {
			copy := *data
			buckets = append(buckets, &copy)
		}
		for _, event := range events {
			var params QuotaDataLogParams
			if err := common.UnmarshalJsonStr(event.Payload, &params); err != nil {
				return err
			}
			buckets = append(buckets, params.hourlyBucket())
		}
		grouped := make(map[string]*QuotaData, len(buckets))
		for _, bucket := range buckets {
			key := quotaDataBucketKey(bucket)
			if saved, ok := grouped[key]; ok {
				saved.TokenUsed += bucket.TokenUsed
				saved.Count += bucket.Count
				saved.Quota += bucket.Quota
				saved.PromptTokens += bucket.PromptTokens
				saved.CompletionTokens += bucket.CompletionTokens
				saved.CacheReadTokens += bucket.CacheReadTokens
				saved.CacheCreationTokens += bucket.CacheCreationTokens
				saved.BreakdownKnownCount += bucket.BreakdownKnownCount
			} else {
				grouped[key] = bucket
			}
		}
		for _, quotaData := range grouped {
			var saved QuotaData
			err := tx.Where(quotaDataBucket(quotaData)).First(&saved).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				if err := tx.Create(quotaData).Error; err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			if err := tx.Model(&QuotaData{}).Where("id = ?", saved.Id).Updates(map[string]any{
				"count":                 gorm.Expr("count + ?", quotaData.Count),
				"quota":                 gorm.Expr("quota + ?", quotaData.Quota),
				"token_used":            gorm.Expr("token_used + ?", quotaData.TokenUsed),
				"cache_read_tokens":     gorm.Expr("cache_read_tokens + ?", quotaData.CacheReadTokens),
				"cache_creation_tokens": gorm.Expr("cache_creation_tokens + ?", quotaData.CacheCreationTokens),
				"prompt_tokens":         gorm.Expr("prompt_tokens + ?", quotaData.PromptTokens),
				"completion_tokens":     gorm.Expr("completion_tokens + ?", quotaData.CompletionTokens),
				"breakdown_known_count": gorm.Expr("breakdown_known_count + ?", quotaData.BreakdownKnownCount),
			}).Error; err != nil {
				return err
			}
		}
		if len(events) > 0 {
			ids := make([]string, 0, len(events))
			for _, event := range events {
				ids = append(ids, event.EventID)
			}
			return tx.Model(&QuotaDataEvent{}).Where("event_id IN ?", ids).Updates(map[string]any{"applied": true, "applied_at": common.GetTimestamp()}).Error
		}
		return nil
	})
	if err == nil {
		CacheQuotaData = make(map[string]*QuotaData)
	}
	return err
}

func GetQuotaDataByUsername(username string, startTime int64, endTime int64) (quotaData []*QuotaData, err error) {
	var quotaDatas []*QuotaData
	// 从quota_data表中查询数据
	err = DB.Table("quota_data").
		Select("user_id, username, model_name, created_at, sum(count) as count, sum(quota) as quota, sum(token_used) as token_used, sum(cache_read_tokens) as cache_read_tokens, sum(cache_creation_tokens) as cache_creation_tokens").
		Where("username = ? and created_at >= ? and created_at <= ?", username, startTime, endTime).
		Group("user_id, username, model_name, created_at").
		Find(&quotaDatas).Error
	return quotaDatas, err
}

func GetQuotaDataByUserId(userId int, startTime int64, endTime int64) (quotaData []*QuotaData, err error) {
	var quotaDatas []*QuotaData
	// 从quota_data表中查询数据
	err = DB.Table("quota_data").
		Select("user_id, username, model_name, created_at, sum(count) as count, sum(quota) as quota, sum(token_used) as token_used, sum(cache_read_tokens) as cache_read_tokens, sum(cache_creation_tokens) as cache_creation_tokens").
		Where("user_id = ? and created_at >= ? and created_at <= ?", userId, startTime, endTime).
		Group("user_id, username, model_name, created_at").
		Find(&quotaDatas).Error
	return quotaDatas, err
}

func GetQuotaDataGroupByUser(startTime int64, endTime int64) (quotaData []*QuotaData, err error) {
	var quotaDatas []*QuotaData
	err = DB.Table("quota_data").
		Select("username, created_at, sum(count) as count, sum(quota) as quota, sum(token_used) as token_used, sum(cache_read_tokens) as cache_read_tokens, sum(cache_creation_tokens) as cache_creation_tokens").
		Where("created_at >= ? and created_at <= ?", startTime, endTime).
		Group("username, created_at").
		Find(&quotaDatas).Error
	return quotaDatas, err
}

func GetAllQuotaDates(startTime int64, endTime int64, username string) (quotaData []*QuotaData, err error) {
	if username != "" {
		return GetQuotaDataByUsername(username, startTime, endTime)
	}
	var quotaDatas []*QuotaData
	// 从quota_data表中查询数据
	// only select model_name, sum(count) as count, sum(quota) as quota, model_name, created_at from quota_data group by model_name, created_at;
	//err = DB.Table("quota_data").Where("created_at >= ? and created_at <= ?", startTime, endTime).Find(&quotaDatas).Error
	err = DB.Table("quota_data").Select("model_name, sum(count) as count, sum(quota) as quota, sum(token_used) as token_used, sum(cache_read_tokens) as cache_read_tokens, sum(cache_creation_tokens) as cache_creation_tokens, created_at").Where("created_at >= ? and created_at <= ?", startTime, endTime).Group("model_name, created_at").Find(&quotaDatas).Error
	return quotaDatas, err
}
