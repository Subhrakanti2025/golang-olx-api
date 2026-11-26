package middleware

type ctxType int

const (
	ctxRequestId ctxType = iota
	userIdKey
)
const (
	requestId = "X-Request-ID"
)
