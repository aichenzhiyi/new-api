package controller

import (
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

func GetCreditPools(c *gin.Context) {
	rows, err := model.GetCreditPools(c.GetInt("id"), c.Query("include_archived") == "1")
	if err != nil {
		enterpriseError(c, err)
		return
	}
	common.ApiSuccess(c, rows)
}
func GetCreditPoolOptions(c *gin.Context) {
	options, err := model.GetCreditPoolOptions(c.GetInt("id"))
	if err != nil {
		enterpriseError(c, err)
		return
	}
	common.ApiSuccess(c, options)
}
func SaveCreditPool(c *gin.Context) {
	id := 0
	if c.Request.Method == http.MethodPut {
		parsed, err := strconv.Atoi(c.Param("id"))
		if err != nil || parsed < 1 {
			common.ApiErrorT(c, "Invalid parameters")
			return
		}
		id = parsed
	}
	var input model.CreditPoolInput
	if err := common.DecodeJson(c.Request.Body, &input); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	before, pool, err := model.SaveCreditPool(c.GetInt("id"), id, input)
	if err != nil {
		enterpriseError(c, err)
		return
	}
	action := "credit_pool.create"
	if id > 0 {
		action = "credit_pool.update"
	}
	recordManageAudit(c, action, map[string]any{"id": pool.Id, "name": pool.Name, "before": before, "after": pool, "reason": input.Reason})
	common.ApiSuccess(c, pool)
}
func ArchiveCreditPool(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if err := common.DecodeJson(c.Request.Body, &input); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	pool, err := model.ArchiveCreditPool(c.GetInt("id"), id, input.Reason)
	if err != nil {
		enterpriseError(c, err)
		return
	}
	recordManageAudit(c, "credit_pool.archive", map[string]any{"id": id, "name": pool.Name, "after": pool, "reason": input.Reason})
	common.ApiSuccess(c, nil)
}
func GetCreditPoolHistory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	page := common.GetPageQuery(c)
	rows, total, err := model.GetCreditPoolHistory(c.GetInt("id"), id, page.GetStartIdx(), page.GetPageSize())
	if err != nil {
		enterpriseError(c, err)
		return
	}
	page.SetTotal(int(total))
	page.SetItems(rows)
	common.ApiSuccess(c, page)
}
