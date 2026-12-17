--- vendor/google.golang.org/grpc/internal/channelz/logging.go.orig	2026-09-17 20:03:25 UTC
+++ vendor/google.golang.org/grpc/internal/channelz/logging.go
@@ -19,8 +19,6 @@ import (
 package channelz
 
 import (
-	"fmt"
-
 	"google.golang.org/grpc/grpclog"
 )
 
@@ -28,48 +26,24 @@ func Info(l grpclog.DepthLoggerV2, e Entity, args ...a
 
 // Info logs and adds a trace event if channelz is on.
 func Info(l grpclog.DepthLoggerV2, e Entity, args ...any) {
-	AddTraceEvent(l, e, 1, &TraceEvent{
-		Desc:     fmt.Sprint(args...),
-		Severity: CtInfo,
-	})
 }
 
 // Infof logs and adds a trace event if channelz is on.
 func Infof(l grpclog.DepthLoggerV2, e Entity, format string, args ...any) {
-	AddTraceEvent(l, e, 1, &TraceEvent{
-		Desc:     fmt.Sprintf(format, args...),
-		Severity: CtInfo,
-	})
 }
 
 // Warning logs and adds a trace event if channelz is on.
 func Warning(l grpclog.DepthLoggerV2, e Entity, args ...any) {
-	AddTraceEvent(l, e, 1, &TraceEvent{
-		Desc:     fmt.Sprint(args...),
-		Severity: CtWarning,
-	})
 }
 
 // Warningf logs and adds a trace event if channelz is on.
 func Warningf(l grpclog.DepthLoggerV2, e Entity, format string, args ...any) {
-	AddTraceEvent(l, e, 1, &TraceEvent{
-		Desc:     fmt.Sprintf(format, args...),
-		Severity: CtWarning,
-	})
 }
 
 // Error logs and adds a trace event if channelz is on.
 func Error(l grpclog.DepthLoggerV2, e Entity, args ...any) {
-	AddTraceEvent(l, e, 1, &TraceEvent{
-		Desc:     fmt.Sprint(args...),
-		Severity: CtError,
-	})
 }
 
 // Errorf logs and adds a trace event if channelz is on.
 func Errorf(l grpclog.DepthLoggerV2, e Entity, format string, args ...any) {
-	AddTraceEvent(l, e, 1, &TraceEvent{
-		Desc:     fmt.Sprintf(format, args...),
-		Severity: CtError,
-	})
 }
