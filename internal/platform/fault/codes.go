package fault

// Mã lỗi trả cho client trong error_code; đổi giá trị là phá hợp đồng API.
const (
	CodeValidation              = "VALIDATION_ERROR"
	CodeInvalidRequest          = "INVALID_REQUEST"
	CodeNotFound                = "NOT_FOUND"
	CodeUnauthorized            = "UNAUTHORIZED"
	CodeUnauthenticated         = "UNAUTHENTICATED"
	CodeForbidden               = "FORBIDDEN"
	CodeInternal                = "INTERNAL_ERROR"
	CodeServiceUnavailable      = "SERVICE_UNAVAILABLE"
	CodeRateLimited             = "RATE_LIMITED"
	CodeInvalidCredentials      = "INVALID_CREDENTIALS"
	CodeInvalidToken            = "INVALID_TOKEN"
	CodeUserBanned              = "USER_BANNED"
	CodeAccountDisabled         = "ACCOUNT_DISABLED"
	CodePendingApproval         = "PENDING_APPROVAL"
	CodeCSRFHeaderMissing       = "CSRF_HEADER_MISSING"
	CodeInvalidStatusTransition = "INVALID_STATUS_TRANSITION"
	CodeEmailTaken              = "EMAIL_TAKEN"
	CodeUsernameTaken           = "USERNAME_TAKEN"
	CodeGameCodeTaken           = "GAME_CODE_TAKEN"
	CodeGameDisabled            = "GAME_DISABLED"
)
