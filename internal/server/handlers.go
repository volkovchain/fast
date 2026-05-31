package server

import (
	"github.com/bytedance/sonic"
	"github.com/rs/zerolog"
	"github.com/valyala/fasthttp"
)

// contentTypeJSON is hoisted to package scope so the []byte is allocated once
// and reused for every response instead of per request.
var contentTypeJSON = []byte("application/json")

type handlers struct {
	log zerolog.Logger
}

func newHandlers(log zerolog.Logger) *handlers {
	return &handlers{log: log}
}

// healthBody is precomputed: the liveness/readiness probe is the hottest path
// in any k8s deployment, so we never serialize it on a per-request basis.
var healthBody = []byte(`{"status":"ok"}`)

// health is the liveness/readiness endpoint. It writes a static, precomputed
// JSON body — no serialization on the hot path, just a buffer copy.
func (h *handlers) health(ctx *fasthttp.RequestCtx) {
	ctx.SetContentTypeBytes(contentTypeJSON)
	ctx.SetStatusCode(fasthttp.StatusOK)
	ctx.SetBody(healthBody)
}

// pingResponse is the example application payload.
type pingResponse struct {
	Message string `json:"message"`
	Time    int64  `json:"time"`
}

// ping is an application-route stub demonstrating high-performance JSON
// serialization via bytedance/sonic. Replace it with real business handlers.
func (h *handlers) ping(ctx *fasthttp.RequestCtx) {
	// ctx.Time() is the request-start time captured by fasthttp; using it
	// avoids an extra time.Now() syscall on the hot path.
	writeJSON(ctx, fasthttp.StatusOK, pingResponse{
		Message: "pong",
		Time:    ctx.Time().UnixMilli(),
	})
}

// writeJSON serializes v with sonic and writes it to the response. sonic uses
// a JIT-compiled, SIMD-accelerated codec that is substantially faster and
// lower-allocation than the standard library's encoding/json.
func writeJSON(ctx *fasthttp.RequestCtx, status int, v any) {
	ctx.SetContentTypeBytes(contentTypeJSON)
	ctx.SetStatusCode(status)

	b, err := sonic.Marshal(v)
	if err != nil {
		ctx.SetStatusCode(fasthttp.StatusInternalServerError)
		ctx.SetBodyString(`{"error":"internal"}`)
		return
	}
	ctx.SetBody(b)
}
