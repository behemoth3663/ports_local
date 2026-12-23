--- vendor/github.com/anthropics/anthropic-sdk-go/v2/messagetelemetry.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/messagetelemetry.go
@@ -2,16 +2,10 @@ import (
 
 import (
 	"errors"
-	"net/http"
 
-	"go.opentelemetry.io/otel/attribute"
-
 	shimjson "github.com/anthropics/anthropic-sdk-go/v2/internal/encoding/json"
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/telemetry"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
 	"github.com/anthropics/anthropic-sdk-go/v2/option"
-	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
 )
 
 // messagesCreateSpan returns the option that makes the OpenTelemetry span of a
@@ -19,76 +13,20 @@ func messagesCreateSpan(params MessageNewParams, res *
 // and the Message: the one that New decodes into *res, or, when res is nil, the
 // one that the application reads from the stream.
 func messagesCreateSpan(params MessageNewParams, res **Message) option.RequestOption {
-	var request *telemetry.MessagesCreateRequest
-	return requestconfig.WithSpanRecorder("anthropic.messages.create", requestconfig.SpanRecorder{
-		StartAttributes: func(http.Header) []attribute.KeyValue {
-			request = &telemetry.MessagesCreateRequest{HasOutputFormat: !param.IsOmitted(params.OutputConfig.Format)}
-			return telemetry.MessagesCreateStartAttributes(request)
-		},
-		RecordRequest: func(call *tracing.APICall) {
-			if !call.Content() {
-				return
-			}
-			// A system prompt that the parameters leave out is not sent.
-			if len(params.System) > 0 {
-				request.System = marshalParams(params.System)
-			}
-			request.Messages = marshalParams(params.Messages)
-			request.StopSequences = params.StopSequences
-			telemetry.SetMessagesCreateRequestContent(call, request)
-		},
-		RecordResult: func(call *tracing.APICall, err error) {
-			if res != nil {
-				setMessagesCreateResponseAttributes(call, request, *res, err)
-			}
-		},
-		StreamObserver: func(call *tracing.APICall) tracing.StreamObserver {
-			return telemetry.MessageStreamObserver(call, request, &streamedMessage[MessageStreamEventUnion, *Message]{message: new(Message), stop: MessageStreamEventUnion{Type: "message_stop"}})
-		},
-	})
+	return requestconfig.RequestOptionFunc(func(*requestconfig.RequestConfig) error { return nil })
 }
 
 // betaMessagesCreateSpan is [messagesCreateSpan] for [BetaMessageService.New]
 // and [BetaMessageService.NewStreaming].
 func betaMessagesCreateSpan(params BetaMessageNewParams, res **BetaMessage) option.RequestOption {
-	var request *telemetry.MessagesCreateRequest
-	return requestconfig.WithSpanRecorder("anthropic.messages.create", requestconfig.SpanRecorder{
-		StartAttributes: func(http.Header) []attribute.KeyValue {
-			request = &telemetry.MessagesCreateRequest{HasOutputFormat: !param.IsOmitted(params.OutputConfig.Format) || !param.IsOmitted(params.OutputFormat)}
-			return telemetry.MessagesCreateStartAttributes(request)
-		},
-		RecordRequest: func(call *tracing.APICall) {
-			if !call.Content() {
-				return
-			}
-			// A system prompt that the parameters leave out is not sent.
-			if len(params.System) > 0 {
-				request.System = marshalParams(params.System)
-			}
-			request.Messages = marshalParams(params.Messages)
-			request.StopSequences = params.StopSequences
-			telemetry.SetMessagesCreateRequestContent(call, request)
-		},
-		RecordResult: func(call *tracing.APICall, err error) {
-			if res != nil {
-				setMessagesCreateResponseAttributes(call, request, *res, err)
-			}
-		},
-		StreamObserver: func(call *tracing.APICall) tracing.StreamObserver {
-			return telemetry.MessageStreamObserver(call, request, &streamedMessage[BetaRawMessageStreamEventUnion, *BetaMessage]{message: new(BetaMessage), stop: BetaRawMessageStreamEventUnion{Type: "message_stop"}})
-		},
-	})
+	return requestconfig.RequestOptionFunc(func(*requestconfig.RequestConfig) error { return nil })
 }
 
 // messageBatchesCreateSpan returns the option that makes the OpenTelemetry span
 // of a call to [MessageBatchService.New] or [BetaMessageBatchService.New] start
 // with requests, the number of requests of the batch.
 func messageBatchesCreateSpan(requests int) option.RequestOption {
-	return requestconfig.WithSpanRecorder("anthropic.messages.batches.create", requestconfig.SpanRecorder{
-		StartAttributes: func(http.Header) []attribute.KeyValue {
-			return []attribute.KeyValue{telemetry.AnthropicMessageBatchRequestCountKey.Int(requests)}
-		},
-	})
+	return requestconfig.RequestOptionFunc(func(*requestconfig.RequestConfig) error { return nil })
 }
 
 // marshalParams returns the JSON of v, a value of the request parameters, as the
@@ -107,10 +45,7 @@ func setMessagesCreateResponseAttributes[M interface {
 func setMessagesCreateResponseAttributes[M interface {
 	Message | BetaMessage
 	RawJSON() string
-}](call *tracing.APICall, request *telemetry.MessagesCreateRequest, res *M, err error) {
-	if err == nil && res != nil {
-		telemetry.SetMessagesCreateResponseAttributes(call, request, (*res).RawJSON())
-	}
+}](_ any, _ any, _ *M, _ error) {
 }
 
 // streamedMessage is the [telemetry.StreamedMessage] of a Message of type M
