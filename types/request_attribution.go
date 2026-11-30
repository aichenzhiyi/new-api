package types

// RequestAttribution contains credential-free identities captured at request
// admission and channel selection. Zero version means historical/unattributed.
// It never changes quantities, prices, funding or quota settlement.
type RequestAttribution struct {
	AttributionVersion  int    `json:"attribution_version" gorm:"not null;default:0;comment:归属快照版本，0为历史未采集，1为已采集"`
	ProjectId           int    `json:"project_id" gorm:"not null;default:0;index;comment:请求开始时的项目ID，0为未归属"`
	ProjectCode         string `json:"project_code" gorm:"size:32;not null;default:'';comment:请求开始时的项目编码快照"`
	ProjectName         string `json:"project_name" gorm:"size:64;not null;default:'';comment:请求开始时的项目名称快照"`
	DepartmentId        int    `json:"department_id" gorm:"not null;default:0;index;comment:请求开始时的费用承担部门ID"`
	DepartmentCode      string `json:"department_code" gorm:"size:32;not null;default:'';comment:请求开始时的部门编码快照"`
	DepartmentName      string `json:"department_name" gorm:"size:64;not null;default:'';comment:请求开始时的部门名称快照"`
	ActualChannelId     int    `json:"actual_channel_id" gorm:"not null;default:0;comment:实际执行渠道ID快照，独立于原计费渠道字段"`
	SupplierAccountId   int    `json:"supplier_account_id" gorm:"not null;default:0;index;comment:实际所选渠道的采购账户ID，0未关联"`
	SupplierAccountName string `json:"supplier_account_name" gorm:"size:128;not null;default:'';comment:实际所选渠道采购账户展示名快照"`
	ProcurementCurrency string `json:"procurement_currency" gorm:"size:3;not null;default:'';comment:实际所选渠道采购币种快照，不代表成本"`
}
