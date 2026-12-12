package v1

// SendBySceneRequest sends a template message attributed to a scene.
type SendBySceneRequest struct {
	ExtCode      int64  `json:"extCode" valid:"required"`
	TemplateCode string `json:"templateCode" valid:"required,stringlength(1|255)"`
	Mobile       string `json:"mobile" valid:"required,stringlength(1|255)"`
	Brand        string `json:"brand"`
	Code         string `json:"code"`
}

// ListHistoryRequest filters message history.
type ListHistoryRequest struct {
	Limit        int64  `json:"limit"`
	Offset       int64  `json:"offset"`
	Mobile       string `json:"mobile"`
	Status       string `json:"status"`
	ReportStatus string `json:"reportStatus"`
	TemplateCode string `json:"templateCode"`
	ExtCode      int64  `json:"extCode"`
	StartTime    string `json:"startTime"`
	EndTime      string `json:"endTime"`
	// Reveal asks for unmasked PII. It only takes effect when the service has
	// historyReveal enabled, which is off by default.
	Reveal bool `json:"reveal" form:"reveal"`
}

// HistoryReply is one message history record.
type HistoryReply struct {
	ID                 int64  `json:"id"`
	Mobile             string `json:"mobile"`
	SendTime           string `json:"sendTime"`
	Status             string `json:"status"`
	Content            string `json:"content"`
	Code               string `json:"code"`
	Message            string `json:"message"`
	MessageID          string `json:"messageId"`
	MessageTemplateID  int64  `json:"messageTemplateId"`
	ExtCode            int64  `json:"extCode"`
	Brand              string `json:"brand"`
	MarketingProgramId int    `json:"marketingProgramId"`
	DemanderId         int64  `json:"demanderId"`
	Provider           string `json:"provider"`
	MessageType        string `json:"messageType"`
	Region             string `json:"region"`
	Parts              int    `json:"parts"`
	ReportStatus       string `json:"reportStatus"`
	ReportTime         string `json:"reportTime"`
	CreatedAt          string `json:"createdAt"`
}

// ListHistoryResponse is a page of message history.
type ListHistoryResponse struct {
	TotalCount int64           `json:"totalCount"`
	Histories  []*HistoryReply `json:"histories"`
}

// MessageReportRequest is the normalized provider delivery report payload.
type MessageReportRequest struct {
	Provider string              `json:"provider" valid:"required,stringlength(1|50)"`
	Reports  []MessageReportItem `json:"reports" valid:"required"`
}

// MessageReportItem is one provider delivery report.
type MessageReportItem struct {
	MessageID string `json:"messageId" valid:"required,stringlength(1|255)"`
	Mobile    string `json:"mobile"`
	Status    string `json:"status" valid:"required,stringlength(1|50)"`
	DoneTime  string `json:"doneTime"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}
