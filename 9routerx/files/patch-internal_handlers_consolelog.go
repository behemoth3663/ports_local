--- internal/handlers/consolelog.go.orig	2026-12-22 13:07:57 UTC
+++ internal/handlers/consolelog.go
@@ -5,13 +5,11 @@ import (
 	json "encoding/json/v2"
 	"io"
 	"net/http"
-	"strconv"
 	"time"
 
 	"9routerx/proxy/internal/handlerutil"
 	"9routerx/proxy/internal/log"
 	"9routerx/proxy/internal/shutdown"
-	"9routerx/proxy/internal/tracing"
 )
 
 // consolePingInterval matches the Next dashboard's 25s keepalive so proxies
@@ -33,19 +31,10 @@ func HandleDebugTraces(w http.ResponseWriter, r *http.
 // HandleDebugTraces returns recent request spans + p50/p95/p99 latency per
 // provider+model. Optional ?n= query caps the span list.
 func HandleDebugTraces(w http.ResponseWriter, r *http.Request) {
-	n := 0
-	if q := r.URL.Query().Get("n"); q != "" {
-		if v, err := strconv.Atoi(q); err == nil && v > 0 {
-			n = v
-		}
-	}
-	body, err := tracing.JSON(n)
-	if err != nil {
-		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
-		return
-	}
-	w.Header().Set("Content-Type", "application/json")
-	_, _ = w.Write(body)
+	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
+		"spans":   []any{},
+		"latency": []any{},
+	})
 }
 
 // HandleConsoleLogsDelete clears the buffered console logs.
