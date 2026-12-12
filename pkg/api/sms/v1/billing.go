package v1

// CreateDemanderRequest creates a billing cost center.
type CreateDemanderRequest struct {
	Category    string `json:"category"`
	Brand       string `json:"brand"`
	IO          string `json:"io" valid:"required,stringlength(1|100)"`
	FiscalYear  string `json:"fiscalYear"`
	BudgetOwner string `json:"budgetOwner"`
	BrandFA     string `json:"brandFA"`
}

// UpdateDemanderRequest updates a billing cost center.
type UpdateDemanderRequest struct {
	Category    *string `json:"category"`
	Brand       *string `json:"brand"`
	IO          *string `json:"io"`
	FiscalYear  *string `json:"fiscalYear"`
	BudgetOwner *string `json:"budgetOwner"`
	BrandFA     *string `json:"brandFA"`
}

// DemanderReply describes a billing cost center.
type DemanderReply struct {
	ID          int64  `json:"id"`
	Category    string `json:"category"`
	Brand       string `json:"brand"`
	IO          string `json:"io"`
	FiscalYear  string `json:"fiscalYear"`
	BudgetOwner string `json:"budgetOwner"`
	BrandFA     string `json:"brandFA"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// ListDemanderRequest filters demanders.
type ListDemanderRequest struct {
	Limit  int64  `json:"limit"`
	Offset int64  `json:"offset"`
	Brand  string `json:"brand"`
	IO     string `json:"io"`
}

// ListDemanderResponse is a page of demanders.
type ListDemanderResponse struct {
	TotalCount int64            `json:"totalCount"`
	Demanders  []*DemanderReply `json:"demanders"`
}

// ReportQuery filters monthly billing reports.
type ReportQuery struct {
	Month  string `json:"month"`
	Limit  int64  `json:"limit"`
	Offset int64  `json:"offset"`
}

// ReportReply is one monthly billing row.
type ReportReply struct {
	ID                 int64   `json:"id"`
	Month              string  `json:"month"`
	FiscalYear         string  `json:"fiscalYear"`
	Brand              string  `json:"brand"`
	IO                 string  `json:"io"`
	DemanderId         int64   `json:"demanderId"`
	MarketingProgramId int     `json:"marketingProgramId"`
	Provider           string  `json:"provider"`
	MessageType        string  `json:"messageType"`
	MsgDeliveryNum     int     `json:"msgDeliveryNum"`
	MsgSucceedNum      int     `json:"msgSucceedNum"`
	MsgReachedNum      int     `json:"msgReachedNum"`
	MsgParts           int     `json:"msgParts"`
	Cost               float64 `json:"cost"`
}

// ReportListResponse is a page of monthly billing rows.
type ReportListResponse struct {
	TotalCount int64          `json:"totalCount"`
	Reports    []*ReportReply `json:"reports"`
}

// ReportDetailReply is one daily billing row.
type ReportDetailReply struct {
	ID                 int64   `json:"id"`
	Date               string  `json:"date"`
	Month              string  `json:"month"`
	FiscalYear         string  `json:"fiscalYear"`
	Brand              string  `json:"brand"`
	IO                 string  `json:"io"`
	DemanderId         int64   `json:"demanderId"`
	MarketingProgramId int     `json:"marketingProgramId"`
	ExtCode            int64   `json:"extCode"`
	Provider           string  `json:"provider"`
	Region             string  `json:"region"`
	MessageType        string  `json:"messageType"`
	MsgDeliveryNum     int     `json:"msgDeliveryNum"`
	MsgSucceedNum      int     `json:"msgSucceedNum"`
	MsgReachedNum      int     `json:"msgReachedNum"`
	MsgParts           int     `json:"msgParts"`
	UnitPrice          float64 `json:"unitPrice"`
	Cost               float64 `json:"cost"`
}

// ReportDetailListResponse is a page of daily billing rows.
type ReportDetailListResponse struct {
	TotalCount int64                `json:"totalCount"`
	Details    []*ReportDetailReply `json:"details"`
}

// RebuildReportRequest rebuilds a day and/or month.
type RebuildReportRequest struct {
	Date  string `json:"date"`
	Month string `json:"month"`
}
