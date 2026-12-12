package v1

// CreateSceneRequest is the payload for allocating a scene (ext code).
// It mirrors the batch service's POST /scene contract so monster can sit
// behind an existing batch deployment.
type CreateSceneRequest struct {
	Account            string `json:"account"`
	App                string `json:"app" valid:"required,stringlength(1|100)"`
	Sign               string `json:"sign" valid:"required,stringlength(1|200)"`
	TokenId            string `json:"tokenId"`
	Provider           string `json:"provider"`
	MarketingProgramId int    `json:"marketingProgramId"`
	TemplateCode       string `json:"templateCode"`
	Brand              string `json:"brand"`
	Prolonged          bool   `json:"prolonged"`
	ExtCode            int64  `json:"extCode"`
}

// SceneReply describes an allocated scene.
type SceneReply struct {
	ID                 int64  `json:"id"`
	ExtCode            int64  `json:"extCode"`
	Account            string `json:"account"`
	App                string `json:"app"`
	Sign               string `json:"sign"`
	TokenId            string `json:"tokenId"`
	Provider           string `json:"provider"`
	MarketingProgramId int    `json:"marketingProgramId"`
	TemplateCode       string `json:"templateCode"`
	Brand              string `json:"brand"`
	Prolonged          bool   `json:"prolonged"`
	Status             string `json:"status"`
	CreatedAt          string `json:"createdAt"`
	UpdatedAt          string `json:"updatedAt"`
}

// ListSceneRequest filters scenes.
type ListSceneRequest struct {
	Limit        int64  `json:"limit"`
	Offset       int64  `json:"offset"`
	ExtCode      int64  `json:"extCode"`
	App          string `json:"app"`
	Brand        string `json:"brand"`
	TemplateCode string `json:"templateCode"`
}

// ListSceneResponse is a page of scenes.
type ListSceneResponse struct {
	TotalCount int64         `json:"totalCount"`
	Scenes     []*SceneReply `json:"scenes"`
}
