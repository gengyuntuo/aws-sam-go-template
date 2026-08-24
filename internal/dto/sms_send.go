package dto

type SmsRequestHeaders struct {
	APIKey    string `header:"X-Api-Key" binding:"required,max=128"`
	Timestamp string `header:"X-Timestamp" binding:"required,number"`
	Nonce     string `header:"X-Nonce" binding:"required,max=32"`
	Signature string `header:"X-Signature" binding:"required,max=128"`
}

type SmsBatchSendRequest struct {
	TemplateID string            `json:"templateId" binding:"required,max=128" example:"8c9a109fffcb4af58bbea3edbb5c63b5"`
	Variables  map[string]string `json:"variables"`
	Phones     []string          `json:"phones" binding:"required,min=1,max=100,dive,required,max=32"`
}

type SmsPersonalizedMessage struct {
	Variables map[string]string `json:"variables"`
	Phone     string            `json:"phone" binding:"required,max=32" example:"13400000000"`
}

type SmsPersonalizedSendRequest struct {
	TemplateID string                   `json:"templateId" binding:"required,max=128" example:"8c9a109fffcb4af58bbea3edbb5c63b5"`
	Messages   []SmsPersonalizedMessage `json:"messages" binding:"required,min=1,max=100,dive"`
}

type SmsVerificationCodeSendRequest struct {
	TemplateID string            `json:"templateId" binding:"required,max=128" example:"8c9a109fffcb4af58bbea3edbb5c63b5"`
	Variables  map[string]string `json:"variables"`
	Phone      string            `json:"phone" binding:"required,max=32" example:"13400000000"`
}

type SmsVerificationCodeVerifyRequest struct {
	TemplateID string `json:"templateId" binding:"required,max=128" example:"8c9a109fffcb4af58bbea3edbb5c63b5"`
	Code       string `json:"code" binding:"required,len=6,number" example:"123456"`
	Phone      string `json:"phone" binding:"required,max=32" example:"13400000000"`
}

type SmsRequestIDResponseDoc = Response[string]
