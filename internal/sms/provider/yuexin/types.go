package yuexin

type batchRequest struct {
	Name       string            `json:"Name"`
	Password   string            `json:"Pwd"`
	SubmitTime string            `json:"Mttime"`
	SignID     string            `json:"SignId"`
	TemplateID string            `json:"TemplateId"`
	Variables  map[string]string `json:"Variables"`
	Phones     string            `json:"Phones"`
	SubID      string            `json:"SubId,omitempty"`
	Extend     string            `json:"Extend,omitempty"`
}

type pointToPointMessage struct {
	Variables map[string]string `json:"Variables"`
	Phones    string            `json:"Phones"`
}

type pointToPointRequest struct {
	Name       string                `json:"Name"`
	Password   string                `json:"Pwd"`
	SubmitTime string                `json:"Mttime"`
	SignID     string                `json:"SignId"`
	TemplateID string                `json:"TemplateId"`
	Messages   []pointToPointMessage `json:"Msgs"`
	SubID      string                `json:"SubId,omitempty"`
	Extend     string                `json:"Extend,omitempty"`
}

type response struct {
	Code      string `json:"ReqCode"`
	Message   string `json:"ReqMsg"`
	RequestID string `json:"ReqId"`
}
