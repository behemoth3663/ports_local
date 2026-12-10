--- internal/stacks/stackruntime/internal/stackeval/planning.go.orig	2026-04-20 17:54:01 UTC
+++ internal/stacks/stackruntime/internal/stackeval/planning.go
@@ -52,10 +52,6 @@ type Plannable interface {
 	// so it's unnecessary and harmful to for one object to try to handle
 	// planning (or plan-time validation) on behalf of some other object.
 	PlanChanges(ctx context.Context) ([]stackplan.PlannedChange, tfdiags.Diagnostics)
-
-	// Our general async planning helper relies on this to name its
-	// tracing span.
-	tracingNamer
 }
 
 func ReportComponentInstance(ctx context.Context, plan *plans.Plan, h *Hooks, seq *hookSeq, scope ConfigComponentExpressionScope[stackaddrs.AbsComponentInstance]) {
