--- vendor/github.com/anthropics/anthropic-sdk-go/v2/betasessiontelemetry.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/betasessiontelemetry.go
@@ -1,10 +1,6 @@ import (
 package anthropic
 
 import (
-	"net/http"
-
-	"go.opentelemetry.io/otel/attribute"
-
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
 	"github.com/anthropics/anthropic-sdk-go/v2/option"
 )
@@ -13,16 +9,5 @@ func sessionsCreateSpan(params BetaSessionNewParams) o
 // call to [BetaSessionService.New] start with the ID of the Agent of params, as the
 // API's span of the same name has it. The Agent is an ID, or an object that has one.
 func sessionsCreateSpan(params BetaSessionNewParams) option.RequestOption {
-	return requestconfig.WithSpanRecorder("anthropic.sessions.create", requestconfig.SpanRecorder{
-		StartAttributes: func(http.Header) []attribute.KeyValue {
-			agentID := params.Agent.OfString.Value
-			if id := params.Agent.GetID(); id != nil {
-				agentID = *id
-			}
-			if agentID == "" {
-				return nil
-			}
-			return []attribute.KeyValue{attribute.String("gen_ai.agent.id", agentID)}
-		},
-	})
+	return requestconfig.RequestOptionFunc(func(*requestconfig.RequestConfig) error { return nil })
 }
