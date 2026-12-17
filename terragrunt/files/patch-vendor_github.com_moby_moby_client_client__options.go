--- vendor/github.com/moby/moby/client/client_options.go.orig	2026-12-19 22:24:57 UTC
+++ vendor/github.com/moby/moby/client/client_options.go
@@ -15,8 +15,6 @@ import (
 	cerrdefs "github.com/containerd/errdefs"
 	"github.com/docker/go-connections/sockets"
 	"github.com/docker/go-connections/tlsconfig"
-	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
-	"go.opentelemetry.io/otel/trace"
 )
 
 type clientConfig struct {
@@ -64,7 +62,7 @@ type clientConfig struct {
 	responseHooks []ResponseHook
 
 	// traceOpts is a list of options to configure the tracing span.
-	traceOpts []otelhttp.Option
+	traceOpts []any
 }
 
 // RequestHook is called for each HTTP request made by the client.
@@ -406,17 +404,17 @@ func WithAPIVersionNegotiation() Opt {
 
 // WithTraceProvider sets the trace provider for the client.
 // If this is not set then the global trace provider is used.
-func WithTraceProvider(provider trace.TracerProvider) Opt {
+func WithTraceProvider(provider any) Opt {
 	return func(c *clientConfig) error {
-		c.traceOpts = append(c.traceOpts, otelhttp.WithTracerProvider(provider))
+		_ = provider
 		return nil
 	}
 }
 
 // WithTraceOptions sets tracing span options for the client.
-func WithTraceOptions(opts ...otelhttp.Option) Opt {
+func WithTraceOptions(opts ...any) Opt {
 	return func(c *clientConfig) error {
-		c.traceOpts = append(c.traceOpts, opts...)
+		_ = opts
 		return nil
 	}
 }
