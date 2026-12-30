--- internal/handlers/chat/fallback.go.orig	2026-12-29 13:22:36 UTC
+++ internal/handlers/chat/fallback.go
@@ -22,7 +22,6 @@ import (
 	"github.com/yanstd888/9routerx/internal/thinking"
 	"github.com/yanstd888/9routerx/internal/tokensaver"
 	"github.com/yanstd888/9routerx/internal/tokensaver/antislop"
-	"github.com/yanstd888/9routerx/internal/tracing"
 	"github.com/yanstd888/9routerx/internal/translator"
 	"github.com/yanstd888/9routerx/internal/usagetracker"
 	"net/http"
@@ -1517,14 +1516,6 @@ func (h *ChatHandler) tryForwardWithConnection(f forwa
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
