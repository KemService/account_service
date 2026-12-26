// Package fault mô tả lỗi nghiệp vụ mà không phụ thuộc HTTP.
package fault

// Kind phân loại lỗi; tầng HTTP ánh xạ Kind sang status.
type Kind int

const (
	Invalid Kind = iota + 1
	Unauthorized
	Forbidden
	NotFound
	Conflict
	TooMany
	// Unavailable là dịch vụ bên ngoài đang lỗi.
	Unavailable
)

// Error là lỗi an toàn để trả cho client.
type Error struct {
	Kind    Kind
	Code    string
	Message string
	Data    any
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// New tạo lỗi nghiệp vụ.
func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

// Validation là lỗi dữ liệu nhập của một trường.
func Validation(field, message string) *Error {
	return &Error{Kind: Invalid, Code: CodeValidation, Message: message, Data: map[string]string{"field": field}}
}

// Missing là lỗi không tìm thấy.
func Missing(what string) *Error {
	return New(NotFound, CodeNotFound, what+" not found")
}
