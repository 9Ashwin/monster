package v1

// CreateTemplateRequest creates a message template and its rate-limit rules.
type CreateTemplateRequest struct {
	TemplateName       string `json:"templateName" valid:"required,stringlength(1|255)"`
	Content            string `json:"content" valid:"required,stringlength(1|2000)"`
	TemplateType       string `json:"templateType"`
	Brand              string `json:"brand" valid:"required,stringlength(1|100)"`
	Providers          string `json:"providers" valid:"required,stringlength(1|255)"`
	Provider           string `json:"provider"`
	TokenId            string `json:"tokenId"`
	TemplateCode       string `json:"templateCode" valid:"required,stringlength(1|255)"`
	Sign               string `json:"sign" valid:"required,stringlength(1|200)"`
	UserId             string `json:"userId"`
	ExtCode            int64  `json:"extCode"`
	DemanderId         int64  `json:"demanderId"`
	MarketingProgramId int    `json:"marketingProgramId"`
	MessageType        string `json:"messageType"`
	TemplateCount      string `json:"templateCount"`
	MobileCount        string `json:"mobileCount"`
	TimeInterval       string `json:"timeInterval"`
	Region             string `json:"region"`

	// Legacy fields kept for wire compatibility; they are not used when a
	// template is created.
	Mobile string `json:"mobile"`
	Code   string `json:"code"`
}

// CreateTemplateResponse returns the created template code.
type CreateTemplateResponse struct {
	OrderID string `json:"orderID"`
	ExtCode int64  `json:"extCode"`
}

// UpdateTemplateRequest updates a template. Nil fields are left unchanged.
type UpdateTemplateRequest struct {
	TemplateName       *string `json:"templateName"`
	Content            *string `json:"content"`
	Type               *string `json:"templateType"`
	Brand              *string `json:"brand"`
	Providers          *string `json:"providers"`
	Provider           *string `json:"provider"`
	TokenId            *string `json:"tokenId"`
	TemplateCode       *string `json:"templateCode"`
	Sign               *string `json:"sign"`
	UserId             *string `json:"userId"`
	ExtCode            *int64  `json:"extCode"`
	DemanderId         *int64  `json:"demanderId"`
	MarketingProgramId *int    `json:"marketingProgramId"`
	MessageType        *string `json:"messageType"`
	TemplateCount      *string `json:"templateCount"`
	MobileCount        *string `json:"mobileCount"`
	TimeInterval       *string `json:"timeInterval"`
	Region             *string `json:"region"`
	Status             *string `json:"status"`

	// Legacy fields kept for wire compatibility.
	Mobile *string `json:"mobile"`
	Code   *string `json:"code"`
}

// TemplateReply describes a template and its routing metadata.
type TemplateReply struct {
	TemplateName       string `json:"templateName"`
	Content            string `json:"content"`
	TemplateType       string `json:"templateType"`
	Brand              string `json:"brand"`
	Providers          string `json:"providers"`
	Provider           string `json:"provider"`
	TokenId            string `json:"tokenId"`
	TemplateCode       string `json:"templateCode"`
	Sign               string `json:"sign"`
	UserId             string `json:"userId"`
	ExtCode            int64  `json:"extCode"`
	DemanderId         int64  `json:"demanderId"`
	MarketingProgramId int    `json:"marketingProgramId"`
	MessageType        string `json:"messageType"`
	Status             string `json:"status"`
	TemplateCount      string `json:"templateCount"`
	MobileCount        string `json:"mobileCount"`
	TimeInterval       string `json:"timeInterval"`
	Region             string `json:"region"`
	Mobile             string `json:"mobile"`
	Code               string `json:"code"`
	CreatedAt          string `json:"createdAt"`
	UpdatedAt          string `json:"updatedAt"`
}

// ListTemplateRequest filters templates.
type ListTemplateRequest struct {
	Limit        int64  `json:"limit"`
	Offset       int64  `json:"offset"`
	TemplateCode string `json:"templateCode"`
	ExtCode      int64  `json:"extCode"`
	Brand        string `json:"brand"`
}

// ListTemplateResponse is a page of templates.
type ListTemplateResponse struct {
	TotalCount int64            `json:"totalCount"`
	Templates  []*TemplateReply `json:"templates"`
}

// GetTemplateRequest identifies a template.
type GetTemplateRequest struct {
	ID string `json:"id" valid:"required,stringlength(1|255)"`
}

// DeleteTemplateRequest identifies a template to delete.
type DeleteTemplateRequest struct {
	ID int64 `json:"id" valid:"required"`
}
