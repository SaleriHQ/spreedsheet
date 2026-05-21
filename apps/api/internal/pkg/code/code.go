package code

const (
	CodeSuccess           = 0
	CodeParamError        = 40001
	CodeEmailFormatError  = 40002
	CodePasswordFormatErr = 40003
	CodeEmailExists       = 40004
	CodeTypeMismatch     = 40005
	CodeLastTableNotDel   = 40006
	CodeFileTooLarge      = 40007
	CodeFileTypeUnsupported = 40008

	CodeTokenInvalid = 40101
	CodeTokenExpired = 40102
	CodeRefreshTokenInvalid = 40103

	CodeNoDocPermission  = 40301
	CodeNoEditPermission = 40302
	CodeOwnerOnly        = 40303

	CodeDocNotFound     = 40401
	CodeTableNotFound   = 40402
	CodeRowNotFound     = 40403
	CodeUserNotFound    = 40404

	CodeServerError = 50001
)