package stigg

import (
	"context"
	"net/http"

	"github.com/Yamashou/gqlgenc/clientv2"
)

// WithIdempotencyKey sends key in the Idempotency-Key header of one call.
func WithIdempotencyKey(key string) clientv2.RequestInterceptor {
	return func(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res interface{}, next clientv2.RequestInterceptorFunc) error {
		req.Header.Set("Idempotency-Key", key)
		return next(ctx, req, gqlInfo, res)
	}
}
