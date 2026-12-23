--- vendor/github.com/anthropics/anthropic-sdk-go/v2/betasessiontoolrunner.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/betasessiontoolrunner.go
@@ -18,16 +18,12 @@ import (
 
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/exitstack"
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/stainlessheader"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/telemetry"
-	"github.com/anthropics/anthropic-sdk-go/v2/internal/tracing"
 	"github.com/anthropics/anthropic-sdk-go/v2/internal/worklease"
 	"github.com/anthropics/anthropic-sdk-go/v2/option"
 	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
 	"github.com/anthropics/anthropic-sdk-go/v2/packages/ssestream"
 	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
 	orderedmap "github.com/pb33f/ordered-map/v2"
-	"github.com/tidwall/gjson"
-	"go.opentelemetry.io/otel/attribute"
 )
 
 // DefaultMaxIdle is used for [SessionToolRunnerOptions.MaxIdle] when it is nil:
@@ -253,7 +249,6 @@ type SessionToolRunner struct {
 	log       *slog.Logger
 	tools     map[string]BetaTool
 	reqOpts   []option.RequestOption
-	telemetry tracing.Options
 
 	parent context.Context
 	ctx    context.Context
@@ -289,7 +284,6 @@ func (r *BetaSessionEventService) NewToolRunner(ctx co
 		),
 		tools:     tools,
 		reqOpts:   reqOpts,
-		telemetry: openTelemetryOptions(ctx, slices.Concat(r.Options, reqOpts)),
 	}
 	rn.parent = ctx
 	rn.ctx, rn.cancel = context.WithCancel(ctx)
@@ -663,10 +657,6 @@ func (r *sessionRun) markStarted(ctx context.Context, 
 	}
 	r.handled[ev.ID] = true
 	ctx = exitstack.NewContext(ctx, r.exitStacks.of(ev.SessionThreadID))
-	if r.runner.telemetry.ConversationID == "" {
-		// An event of the primary thread names no thread.
-		conversationID = cmp.Or(ev.SessionThreadID, r.view.primaryThreadID)
-	}
 	return ctx, conversationID, true
 }
 
@@ -679,18 +669,9 @@ func (r *sessionRun) execute(ctx context.Context, ev *
 		return call.withResult(textOnlyResult(fmt.Sprintf("tool input could not be re-encoded: %v", err)), true)
 	}
 
-	resourceIDs := []attribute.KeyValue{attribute.String("anthropic.session.id", runner.sessionID)}
-	if ev.SessionThreadID != "" {
-		resourceIDs = append(resourceIDs, attribute.String("anthropic.session.thread.id", ev.SessionThreadID))
-	}
-	if conversationID != "" {
-		resourceIDs = append(resourceIDs, telemetry.GenAIConversationIDKey.String(conversationID))
-	}
 	timesOutAt := time.Now().Add(runner.opts.ToolTimeout)
 	toolCtx, cancel := context.WithDeadline(ctx, timesOutAt)
 	defer cancel()
-	toolsetName := gjson.Get(ev.RawJSON(), "toolset_name").String()
-	toolCtx, span := telemetry.StartToolUseSpan(toolCtx, runner.telemetry, toolSpanName(tool, !call.Custom), call.Name, toolsetName, tool.Description, call.ToolUseID, resourceIDs...)
 
 	blocks, err := r.executeOrAbandon(toolCtx, timesOutAt, tool, input)
 	// An earlier deadline is that of the caller's context, which stops the runner.
@@ -709,7 +690,6 @@ func (r *sessionRun) execute(ctx context.Context, ev *
 		blocks = textOnlyResult("(no output)")
 	}
 
-	telemetry.EndToolUseSpan(ctx, span, runner.telemetry, input, sentToolResultContent(blocks), err)
 	return call.withResult(blocks, err != nil)
 }
 
@@ -1156,11 +1136,8 @@ type resultPoster struct {
 	timeout time.Duration
 }
 
-func newResultPoster(run *sessionRun, conversationID string) *resultPoster {
+func newResultPoster(run *sessionRun, _ string) *resultPoster {
 	opts := run.runner.reqOpts
-	if conversationID != "" {
-		opts = append(slices.Clip(opts), option.WithOpenTelemetryConversationID(conversationID))
-	}
 	return &resultPoster{run: run, opts: opts, beganAt: time.Now(), backoff: sessionRunnerSendBackoffStart, timeout: run.runner.opts.SendTimeout}
 }
 
