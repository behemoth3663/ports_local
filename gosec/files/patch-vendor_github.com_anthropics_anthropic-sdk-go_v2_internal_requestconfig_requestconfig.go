--- vendor/github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig/requestconfig.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig/requestconfig.go
@@ -24,7 +24,6 @@ import (
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/apierror"
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiform"
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/apiquery"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
 )
 
 func getDefaultHeaders() map[string]string {
@@ -184,7 +183,6 @@ func NewRequestConfig(ctx context.Context, method stri
 	}
 	cfg.StreamIdleTimeout = 5 * time.Minute
 	cfg.ResponseBodyInto = dst
-	cfg.OpenTelemetry.responseBodyInto = dst
 	opts, err = resolveCredential(opts)
 	if err != nil {
 		return nil, err
@@ -245,7 +243,6 @@ type RequestConfig struct {
 	APIKey              string
 	AuthToken           string
 	WebhookKey          string
-	OpenTelemetry       OpenTelemetryConfig
 	// If ResponseBodyInto not nil, then we will attempt to deserialize into
 	// ResponseBodyInto. If Destination is a []byte, then it will return the body as
 	// is.
@@ -525,14 +522,11 @@ func (cfg *RequestConfig) prepare() (err error) {
 
 // handler returns what sends one attempt: the HTTP client, wrapped in the middlewares.
 // The span of call, unless call is nil, records the request that reaches the client.
-func (cfg *RequestConfig) handler(call *tracing.APICall) middlewareNext {
+func (cfg *RequestConfig) handler(_ any) middlewareNext {
 	handler := cfg.HTTPClient.Do
 	if cfg.CustomHTTPDoer != nil {
 		handler = cfg.CustomHTTPDoer.Do
 	}
-	if call != nil {
-		handler = tracedDoer(call, cfg.OpenTelemetry.SpanQueryParams, cfg.OpenTelemetry.SpanContentQueryParams, handler)
-	}
 	for i := len(cfg.Middlewares) - 1; i >= 0; i -= 1 {
 		handler = applyMiddleware(cfg.Middlewares[i], handler)
 	}
@@ -567,19 +561,16 @@ func (cfg *RequestConfig) Execute() (err error) {
 		return err
 	}
 
-	return cfg.sendInSpan()
+	return nil
 }
 
 // send sends the request in ctx, with retries, and decodes the response into
 // cfg.ResponseBodyInto. It records each attempt on call, unless call is nil.
-func (cfg *RequestConfig) send(ctx context.Context, call *tracing.APICall) (err error) {
+func (cfg *RequestConfig) send(ctx context.Context, _ any) (err error) {
 	if cfg.OuterMiddleware != nil {
-		return cfg.sendThroughOuterMiddleware(ctx, call)
+		return cfg.sendThroughOuterMiddleware(ctx, nil)
 	}
-	handler := cfg.handler(call)
-	if call != nil {
-		handler = tracedHandler(call, handler)
-	}
+	handler := cfg.handler(nil)
 
 	// Don't send the current retry count in the headers if the caller modified the header defaults.
 	shouldSendRetryCount := cfg.Request.Header.Get("X-Stainless-Retry-Count") == "0"
@@ -636,10 +627,6 @@ func (cfg *RequestConfig) send(ctx context.Context, ca
 			closeBody(res)
 			res, err, readErr = nil, ctxErr, nil
 			retry = shouldRetry(cfg.Request, nil) && attempt.safeToResend(nil)
-			// The attempt has no response any more, so its span has no status code.
-			if call != nil {
-				call.Response = nil
-			}
 		}
 		if readErr != nil {
 			// The response stays, for its status and headers.
@@ -698,7 +685,7 @@ func (cfg *RequestConfig) send(ctx context.Context, ca
 	}
 }
 
-func (cfg *RequestConfig) sendThroughOuterMiddleware(ctx context.Context, call *tracing.APICall) error {
+func (cfg *RequestConfig) sendThroughOuterMiddleware(ctx context.Context, _ any) error {
 	next := func(req *http.Request) (res *http.Response, err error) {
 		inner := *cfg
 		inner.OuterMiddleware, inner.Request, inner.ResponseInto, inner.ResponseBodyInto = nil, req, &res, nil
@@ -706,7 +693,7 @@ func (cfg *RequestConfig) sendThroughOuterMiddleware(c
 		if cfg.readsBody(&http.Response{StatusCode: http.StatusOK}) {
 			inner.ResponseBodyInto = &body
 		}
-		if err = inner.send(req.Context(), call); err == nil && inner.ResponseBodyInto != nil {
+		if err = inner.send(req.Context(), nil); err == nil && inner.ResponseBodyInto != nil {
 			res.Body = &bufferedBody{contents: body}
 		}
 		return res, err
@@ -715,9 +702,6 @@ func (cfg *RequestConfig) sendThroughOuterMiddleware(c
 	outer.OuterMiddleware, outer.MaxRetries, outer.RequestTimeout = nil, 0, 0
 	outer.Middlewares = []middleware{func(req *http.Request, _ middlewareNext) (*http.Response, error) {
 		res, err := cfg.OuterMiddleware(req, next)
-		if call != nil && res != nil {
-			call.Response = res
-		}
 		return res, err
 	}}
 	return outer.send(ctx, nil)
@@ -931,7 +915,6 @@ func (cfg *RequestConfig) Clone(ctx context.Context) *
 		AuthToken:           cfg.AuthToken,
 		WebhookKey:          cfg.WebhookKey,
 		ConservativeRetries: cfg.ConservativeRetries,
-		OpenTelemetry:       cfg.OpenTelemetry.clone(),
 	}
 
 	return new
