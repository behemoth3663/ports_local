--- internal/stacks/stackruntime/internal/stackeval/applying.go.orig	2026-04-20 17:54:01 UTC
+++ internal/stacks/stackruntime/internal/stackeval/applying.go
@@ -68,10 +68,6 @@ type Applyable interface {
 	// evaluating other objects. Those will be collected separately by calling
 	// this same method on those other objects.
 	CheckApply(ctx context.Context) ([]stackstate.AppliedChange, tfdiags.Diagnostics)
-
-	// Our general async planning helper relies on this to name its
-	// tracing span.
-	tracingNamer
 }
 
 // ApplyableComponentInstance is an interface that represents a single instance
