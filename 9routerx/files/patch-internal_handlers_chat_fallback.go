--- internal/handlers/chat/fallback.go.orig	2026-12-10 21:41:40 UTC
+++ internal/handlers/chat/fallback.go
@@ -16,7 +16,6 @@ import (
 	"9routerx/proxy/internal/thinking"
 	"9routerx/proxy/internal/tokensaver"
 	"9routerx/proxy/internal/tokensaver/antislop"
-	"9routerx/proxy/internal/tracing"
 	"9routerx/proxy/internal/translator"
 	"9routerx/proxy/internal/usagetracker"
 	"bytes"
@@ -1402,14 +1401,6 @@ func (h *ChatHandler) tryForwardWithConnection(f forwa
 	}
 
 	var zc *internalproxy.ZeroContentError
-	status := chatTraceStatus(ctx, fwdErr, completed)
-	tracing.Record(tracing.Span{
-		Provider:   provider,
-		Model:      model,
-		Status:     status,
-		DurationMs: latencyMs,
-		TTFTMs:     metrics.TTFT,
-	})
 
 	usage := translator.GetAndClearUsage(ctx)
 	if completed {
