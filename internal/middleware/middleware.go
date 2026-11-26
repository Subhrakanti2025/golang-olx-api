package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestId)
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Add(requestId, id)
		ctx := context.WithValue(r.Context(), ctxRequestId, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})

}

func GetRequestId(ctx context.Context) string {
	requestId := ctx.Value(ctxRequestId).(string)
	return requestId
}
