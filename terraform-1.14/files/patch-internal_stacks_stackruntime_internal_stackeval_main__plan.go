--- internal/stacks/stackruntime/internal/stackeval/main_plan.go.orig	2026-04-20 17:54:01 UTC
+++ internal/stacks/stackruntime/internal/stackeval/main_plan.go
@@ -196,9 +196,6 @@ func (m *Main) walkPlanObjectChanges(ctx context.Conte
 // contribute changes to the plan, which should each implement [Plannable].
 func (m *Main) walkPlanObjectChanges(ctx context.Context, walk *planWalk, obj Plannable) {
 	walk.AsyncTask(ctx, func(ctx context.Context) {
-		ctx, span := tracer.Start(ctx, obj.tracingName()+" planning")
-		defer span.End()
-
 		changes, diags := obj.PlanChanges(ctx)
 		for _, change := range changes {
 			walk.out.AnnouncePlannedChange(ctx, change)
