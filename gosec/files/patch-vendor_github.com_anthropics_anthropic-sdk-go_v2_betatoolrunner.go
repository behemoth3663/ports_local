--- vendor/github.com/anthropics/anthropic-sdk-go/v2/betatoolrunner.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/betatoolrunner.go
@@ -6,20 +6,14 @@ import (
 	"errors"
 	"fmt"
 	"iter"
-	"net/http"
 	"os"
 	"runtime"
 	"slices"
 	"sync"
 
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/requestconfig"
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/stainlessheader"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/telemetry"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
 	"github.com/anthropics/anthropic-sdk-go/v2/option"
 	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
-	"go.opentelemetry.io/otel/codes"
-	"go.opentelemetry.io/otel/trace"
 	"golang.org/x/sync/errgroup"
 )
 
@@ -76,10 +70,6 @@ type betaToolRunnerBase struct {
 	// meanwhile: there is nothing new to summarize.
 	compacting         bool
 	pendingToolChanges []BetaSystemMessageParamContentUnion
-
-	// telemetry configures the OpenTelemetry spans of the current loop.
-	telemetry tracing.Options
-	loopSpan  *toolRunnerLoopSpan
 }
 
 // toolRunnerLoopSpan is the span of the current loop. It is the argument of the
@@ -87,53 +77,31 @@ type toolRunnerLoopSpan struct {
 // this type points back to the runner.
 type toolRunnerLoopSpan struct {
 	mu sync.Mutex
-	// span is anthropic.messages.tool_runner, or nil when no loop is running.
-	span trace.Span
 	// off is whether the current loop found the spans off: its steps do not look again.
 	off bool
 }
 
 // take returns the open span, or nil, and leaves the loop without one. mu is not held
 // while the span ends: a span processor may block, and the cleanup would wait for mu.
-func (s *toolRunnerLoopSpan) take() trace.Span {
+func (s *toolRunnerLoopSpan) take() any {
 	s.mu.Lock()
 	defer s.mu.Unlock()
 	s.off = false
-	span := s.span
-	s.span = nil
-	return span
+	return nil
 }
 
 // end ends the span of a loop that ended with err, or with no error. A canceled
 // context is not a failure, so it leaves the status unset.
-func (s *toolRunnerLoopSpan) end(err error) {
-	span := s.take()
-	if span == nil {
-		return
-	}
-	tracing.Guard(func() {
-		defer span.End()
-		if err != nil {
-			tracing.SetErrorStatus(span, err, "")
-		} else {
-			span.SetStatus(codes.Ok, "")
-		}
-	})
+func (s *toolRunnerLoopSpan) end(_ error) {
 }
 
 // stop ends the span of a loop that the application stopped. The status stays unset.
 func (s *toolRunnerLoopSpan) stop() {
-	if span := s.take(); span != nil {
-		tracing.Guard(func() { span.End() })
-	}
 }
 
 // stopDropped is the runner's cleanup. An open span ends on a goroutine of its own: a span
 // processor may block, and other cleanups would wait for it.
 func (s *toolRunnerLoopSpan) stopDropped() {
-	if span := s.take(); span != nil {
-		go tracing.Guard(func() { span.End() })
-	}
 }
 
 func newBetaToolRunnerBase(messageService *BetaMessageService, tools []BetaTool, params BetaToolRunnerParams, opts []option.RequestOption) betaToolRunnerBase {
@@ -160,7 +128,6 @@ func newBetaToolRunnerBase(messageService *BetaMessage
 		Params:         params,
 		toolMap:        toolMap,
 		opts:           opts,
-		loopSpan:       &toolRunnerLoopSpan{},
 	}
 	if !params.DisableThread && messageService.supportsMessageThreads(opts) {
 		base.thread = messageService.NewThread(BetaMessageThreadCreateParams{
@@ -195,7 +162,6 @@ func newBetaToolRunnerBaseOverThread(thread *BetaMessa
 		Params:         params,
 		toolMap:        toolMap,
 		opts:           append([]option.RequestOption{stainlessheader.With(stainlessheader.BetaToolRunner)}, opts...),
-		loopSpan:       &toolRunnerLoopSpan{},
 	}
 }
 
@@ -203,7 +169,6 @@ func (t *BetaMessageThread) NewToolRunner(tools []Beta
 // and sends no request. During the run, change request fields through the runner.
 func (t *BetaMessageThread) NewToolRunner(tools []BetaTool, opts ...option.RequestOption) *BetaToolRunner {
 	runner := &BetaToolRunner{betaToolRunnerBase: newBetaToolRunnerBaseOverThread(t, tools, opts)}
-	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
 	return runner
 }
 
@@ -211,7 +176,6 @@ func (t *BetaMessageThread) NewToolRunnerStreaming(too
 // like [BetaMessageThread.NewToolRunner].
 func (t *BetaMessageThread) NewToolRunnerStreaming(tools []BetaTool, opts ...option.RequestOption) *BetaToolRunnerStreaming {
 	runner := &BetaToolRunnerStreaming{betaToolRunnerBase: newBetaToolRunnerBaseOverThread(t, tools, opts)}
-	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
 	return runner
 }
 
@@ -391,18 +355,6 @@ func determineNextStepFromStopReason(reason BetaStopRe
 	}
 }
 
-// openTelemetryOptions returns the OpenTelemetry options of the requests that a
-// tool runner sends with opts, for the runner's own spans.
-func openTelemetryOptions(ctx context.Context, opts []option.RequestOption) tracing.Options {
-	// The options apply to an empty JSON request as they do to the runner's requests.
-	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodPost, "", []byte("{}"), nil, opts...)
-	if err != nil {
-		off := false
-		return tracing.Options{Traces: tracing.TracesOptions{Enabled: &off}}
-	}
-	return cfg.OpenTelemetry.Options
-}
-
 // startToolRunnerSpan starts the tool runner span of a loop, when no loop is
 // running, and returns runnerCtx: ctx, the context that the application passed
 // to the step, with the tool runner span. A loop whose first step found the
@@ -414,21 +366,7 @@ func (b *betaToolRunnerBase) startToolRunnerSpan(ctx c
 // inside the tool runner span, whichever context the step was called with. The
 // application's own context is never changed.
 func (b *betaToolRunnerBase) startToolRunnerSpan(ctx context.Context) context.Context {
-	b.loopSpan.mu.Lock()
-	defer b.loopSpan.mu.Unlock()
-	if b.completed || b.loopSpan.off {
 		return ctx
-	}
-	if b.loopSpan.span == nil {
-		b.telemetry = openTelemetryOptions(ctx, slices.Concat(b.messageService.Options, b.threadOptions(), b.opts))
-		hasOutputFormat := !param.IsOmitted(b.Params.OutputConfig.Format) || !param.IsOmitted(b.Params.OutputFormat)
-		b.loopSpan.span = telemetry.StartToolRunnerSpan(ctx, b.telemetry, string(b.Params.Model), hasOutputFormat)
-		b.loopSpan.off = b.loopSpan.span == nil
-	}
-	if b.loopSpan.span == nil {
-		return ctx
-	}
-	return trace.ContextWithSpan(ctx, b.loopSpan.span)
 }
 
 // executeTools processes any tool use blocks in the given message and returns a tool result message.
@@ -622,13 +560,11 @@ func (b *betaToolRunnerBase) executeToolUse(ctx contex
 		)
 	}
 
-	ctx, span := telemetry.StartToolUseSpan(ctx, b.telemetry, toolSpanName(tool, false), toolUse.Name, toolUse.ToolsetName, tool.Description, toolUse.ID)
 	content, err := tool.Execute(ctx, inputBytes)
 	result := BetaToolResultBlockParam{ToolUseID: toolUse.ID, Content: content}
 	if err != nil {
 		result = newBetaToolResultErrorBlockParam(toolUse.ID, fmt.Sprintf("Error: %v", err))
 	}
-	telemetry.EndToolUseSpan(ctx, span, b.telemetry, inputBytes, result.Content, err)
 	return result
 }
 
@@ -639,9 +575,6 @@ func toolSpanName(tool BetaTool, agentTool bool) strin
 	if agentTool {
 		return "anthropic.tool_use"
 	}
-	if _, ok := tool.(telemetry.MCPHelperTool); ok {
-		return "anthropic.mcp_tool_use"
-	}
 	return "anthropic.custom_tool_use"
 }
 
@@ -960,7 +893,6 @@ func (r *BetaMessageService) NewToolRunner(tools []Bet
 	runner := &BetaToolRunner{
 		betaToolRunnerBase: newBetaToolRunnerBase(r, tools, params, opts),
 	}
-	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
 	return runner
 }
 
@@ -979,8 +911,6 @@ func (r *BetaToolRunner) NextMessage(ctx context.Conte
 	runnerCtx := r.startToolRunnerSpan(ctx)
 	message, err := r.nextMessage(runnerCtx)
 	if message == nil {
-		// The loop has ended: it is complete, or it failed.
-		r.loopSpan.end(err)
 		// The cleanup of a runner that nothing else refers to would end the span first, with no status.
 		runtime.KeepAlive(r)
 	}
@@ -1050,7 +980,6 @@ func (r *BetaToolRunner) All(ctx context.Context) iter
 //	}
 func (r *BetaToolRunner) All(ctx context.Context) iter.Seq2[*BetaMessage, error] {
 	return func(yield func(*BetaMessage, error) bool) {
-		defer r.loopSpan.stop()
 		for {
 			message, err := r.NextMessage(ctx)
 			r.err = err
@@ -1091,7 +1020,6 @@ func (r *BetaMessageService) NewToolRunnerStreaming(to
 	runner := &BetaToolRunnerStreaming{
 		betaToolRunnerBase: newBetaToolRunnerBase(r, tools, params, opts),
 	}
-	runtime.AddCleanup(runner, (*toolRunnerLoopSpan).stopDropped, runner.loopSpan)
 	return runner
 }
 
@@ -1123,11 +1051,8 @@ func (r *BetaToolRunnerStreaming) NextStreaming(ctx co
 		})
 		switch {
 		case failed != nil:
-			r.loopSpan.end(failed)
 		case stopped:
-			r.loopSpan.stop()
 		case r.completed:
-			r.loopSpan.end(nil)
 		}
 		// The cleanup of a runner that nothing else refers to would end the span first, with no status.
 		runtime.KeepAlive(r)
@@ -1207,7 +1132,6 @@ func (r *BetaToolRunnerStreaming) AllStreaming(ctx con
 //	}
 func (r *BetaToolRunnerStreaming) AllStreaming(ctx context.Context) iter.Seq2[iter.Seq2[BetaRawMessageStreamEventUnion, error], error] {
 	return func(yield func(iter.Seq2[BetaRawMessageStreamEventUnion, error], error) bool) {
-		defer r.loopSpan.stop()
 		for !r.completed {
 			eventSeq := r.NextStreaming(ctx)
 			if !yield(eventSeq, nil) {
