package errorsx

// 定义了应用中所有通用的业务错误。
// 业务逻辑层应该返回这些预定义的错误，由表现层（如 Gin 中间件）统一处理并转换为合适的 HTTP 响应。

const (
	// 成功

	CodeSuccess = 200

	// 客户端错误 4xx

	CodeBadRequest      = 400
	CodeUnauthorized    = 401
	CodeForbidden       = 403
	CodeRecordNotFound  = 404
	CodeTooManyRequests = 429

	// 服务端错误 5xx

	CodeInternalServerError = 500
	CodeServiceError        = 501
	CodeDatabaseError       = 502
	CodeCacheError          = 503

	// 业务错误 1xxx

	CodeValidationError  = 1001
	CodeUserNotFound     = 1002
	CodeUserExists       = 1003
	CodePasswordError    = 1004
	CodeTokenExpired     = 1005
	CodeTokenInValid     = 1006
	CodePermissionDenied = 1007
)

var (
	// 成功
	Success = New(CodeSuccess, "ok")

	// 客户端错误 4xx
	BadRequestError      = New(CodeBadRequest, "bad request")
	UnauthorizedError    = New(CodeUnauthorized, "unauthorized")
	ForbiddenError       = New(CodeForbidden, "forbidden")
	RecordNotFoundError  = New(CodeRecordNotFound, "not found")
	TooManyRequestsError = New(CodeTooManyRequests, "too many requests")

	// 服务端错误 5xx
	InternalServerError = New(CodeInternalServerError, "internal server error")
	ServiceError        = New(CodeServiceError, "service error")
	DatabaseError       = New(CodeDatabaseError, "database error")
	CacheError          = New(CodeCacheError, "cache error")

	// 业务错误 1xxx
	ValidationError       = New(CodeValidationError, "validation error")
	UserNotFoundError     = New(CodeUserNotFound, "user not found")
	UserExistsError       = New(CodeUserExists, "user exists")
	PasswordError         = New(CodePasswordError, "password error")
	TokenExpiredError     = New(CodeTokenExpired, "token expired")
	TokenInValidError     = New(CodeTokenInValid, "token is invalid")
	PermissionDeniedError = New(CodePermissionDenied, "permission denied")
)
