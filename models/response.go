package models

import "time"

// Response 统一响应结构
type Response struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
	Time    string                 `json:"time"`
}

// NewResponse 创建新的响应
func NewResponse(code int, message string, data map[string]interface{}) Response {
	return Response{
		Code:    code,
		Message: message,
		Data:    data,
		Time:    time.Now().Format(time.RFC3339),
	}
}

// SuccessResponse 创建成功响应
func SuccessResponse(message string, data map[string]interface{}) Response {
	return NewResponse(200, message, data)
}

// ErrorResponse 创建错误响应
func ErrorResponse(code int, message string, err error) Response {
	data := make(map[string]interface{})
	if err != nil {
		data["error"] = err.Error()
	}
	return NewResponse(code, message, data)
}
