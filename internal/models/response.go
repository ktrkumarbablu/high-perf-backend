package models

// Response represents the API response structure
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// NewSuccessResponse creates a successful response
func NewSuccessResponse(message string, data interface{}) *Response {
	return &Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// NewErrorResponse creates an error response
func NewErrorResponse(message string, err error) *Response {
	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}
	return &Response{
		Success: false,
		Message: message,
		Error:   errMsg,
	}
}
