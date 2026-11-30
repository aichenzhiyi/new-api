package model

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
)

// Task visibility follows the credential's fixed project; a user owning keys
// for two projects cannot retrieve one project's task using the other's key.
func TaskAllowedForRequest(task *Task, requests ...*gin.Context) bool {
	if task == nil {
		return false
	}
	if len(requests) == 0 || requests[0] == nil {
		return true
	}
	snapshot, ok := common.GetContextKeyType[types.RequestAttribution](requests[0], constant.ContextKeyRequestAttribution)
	if !ok {
		return true
	}
	projectId := 0
	if task.PrivateData.Attribution != nil {
		projectId = task.PrivateData.Attribution.ProjectId
	}
	return snapshot.ProjectId == projectId
}

func MidjourneyAllowedForRequest(task *Midjourney, requests ...*gin.Context) bool {
	if len(requests) == 0 || requests[0] == nil {
		return true
	}
	snapshot, ok := common.GetContextKeyType[types.RequestAttribution](requests[0], constant.ContextKeyRequestAttribution)
	if !ok {
		return true
	}
	var attribution types.RequestAttribution
	if task.AttributionData != "" {
		if err := common.UnmarshalJsonStr(task.AttributionData, &attribution); err != nil {
			return false
		}
	}
	return snapshot.ProjectId == attribution.ProjectId
}
