--- vendor/github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig/otel_platform.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig/otel_platform.go
@@ -5,7 +5,6 @@ func WithOpenTelemetryPlatform(platform string) Reques
 // that of the SDK with platform, the name of the client's package, after it.
 func WithOpenTelemetryPlatform(platform string) RequestOption {
 	return RequestOptionFunc(func(r *RequestConfig) error {
-		r.OpenTelemetry.Platform = platform
 		return nil
 	})
 }
