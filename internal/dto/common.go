package dto

type ErrorResponse struct {
	Code    int    `json:"code" example:"1"`
	Message string `json:"message" example:"error message"`
}

type MessageResponse struct {
	Message string `json:"message" example:"hello world"`
}

func NewErrorResponse(code int, message string) ErrorResponse {
	return ErrorResponse{Code: code, Message: message}
}
