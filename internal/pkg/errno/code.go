package errno

// Third-party status codes.

var (
	AiliCloudSuccess = &Errno{HTTP: 200, Code: "0", Message: "suc"}
	SmsSuccess       = &Errno{HTTP: 200, Code: "0", Message: "suc"}
)

var (
	// OK means the request succeeded.
	OK = &Errno{HTTP: 200, Code: "", Message: ""}

	// InternalServerError covers every unknown server-side failure.
	InternalServerError = &Errno{HTTP: 500, Code: "InternalError", Message: "Internal server error."}

	// ErrPageNotFound means no route matched.
	ErrPageNotFound = &Errno{HTTP: 404, Code: "ResourceNotFound.PageNotFound", Message: "Page not found."}

	// ErrBind means the request body could not be bound.
	ErrBind = &Errno{HTTP: 400, Code: "InvalidParameter.BindError", Message: "Error occurred while binding the request body to the struct."}

	// ErrInvalidParameter covers parameter validation failures.
	ErrInvalidParameter = &Errno{HTTP: 400, Code: "InvalidParameter", Message: "Parameter verification failed."}

	// ErrSignToken means the JWT could not be signed.
	ErrSignToken = &Errno{HTTP: 401, Code: "AuthFailure.SignTokenError", Message: "Error occurred while signing the JSON web token."}

	// ErrTokenInvalid means the JWT is malformed or rejected.
	ErrTokenInvalid = &Errno{HTTP: 401, Code: "AuthFailure.TokenInvalid", Message: "Token was invalid."}

	// ErrUnauthorized means the caller is not allowed to perform the request.
	ErrUnauthorized = &Errno{HTTP: 401, Code: "AuthFailure.Unauthorized", Message: "Unauthorized."}

	ErrUserAlreadyExist = &Errno{HTTP: 400, Code: "FailedOperation.UserAlreadyExist", Message: "User already exist."}

	ErrIdempotentTokenExpired = &Errno{HTTP: 400, Code: "IdempotentToken.Expired", Message: "idempotent token is invalid"}

	ErrTemplateCount  = &Errno{HTTP: 400, Code: "TemplateCountFailure.ExceedLimit", Message: "Exceed limit for this template"}
	ErrMobileCount    = &Errno{HTTP: 400, Code: "MobileCountFailure.ExceedLimit", Message: "Exceed limit for this phone"}
	ErrTimestampCount = &Errno{HTTP: 400, Code: "TimestampCountFailure.TooFrequently", Message: "Sent message too frequently"}

	ErrTemplateNotFound      = &Errno{HTTP: 404, Code: "ResourceNotFound.TemplateNotFound", Message: "Template not found."}
	ErrConfigurationNotFound = &Errno{HTTP: 404, Code: "ResourceNotFound.ConfigurationNotFound", Message: "No rate-limit configuration for this template."}

	ErrVerifyCodeNotFound     = &Errno{HTTP: 400, Code: "VerifyCode.NotFound", Message: "Verification code expired or never issued."}
	ErrVerifyCodeIncorrect    = &Errno{HTTP: 400, Code: "VerifyCode.Incorrect", Message: "Verification code is incorrect."}
	ErrVerifyCodeTooManyTries = &Errno{HTTP: 429, Code: "VerifyCode.TooManyAttempts", Message: "Too many verification attempts, request a new code."}

	ErrUserNotFound      = &Errno{HTTP: 400, Code: "FailedOperation.UserNotFound", Message: "User not found."}
	ErrPasswordIncorrect = &Errno{HTTP: 401, Code: "AuthFailure.PasswordIncorrect", Message: "Username or password is invalid."}
	ErrDatabaseOperation = &Errno{HTTP: 500, Code: "InternalError.Database", Message: "Database operation failed."}

	ErrSceneNotFound      = &Errno{HTTP: 404, Code: "ResourceNotFound.SceneNotFound", Message: "Scene not found."}
	ErrSceneAlreadyExist  = &Errno{HTTP: 400, Code: "FailedOperation.SceneAlreadyExist", Message: "Scene already exists."}
	ErrExtCodeInvalid     = &Errno{HTTP: 400, Code: "InvalidParameter.ExtCode", Message: "Ext code is outside the allowed range."}
	ErrExtCodeExhausted   = &Errno{HTTP: 500, Code: "InternalError.ExtCodeExhausted", Message: "No ext code is available."}
	ErrDemanderNotFound   = &Errno{HTTP: 404, Code: "ResourceNotFound.DemanderNotFound", Message: "Demander not found."}
	ErrDemanderIOExists   = &Errno{HTTP: 400, Code: "FailedOperation.DemanderIOExists", Message: "The IO already exists."}
	ErrMessageReportEmpty = &Errno{HTTP: 400, Code: "InvalidParameter.ReportEmpty", Message: "The report list is empty."}
)
