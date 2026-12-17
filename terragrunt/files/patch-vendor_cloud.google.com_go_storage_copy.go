--- vendor/cloud.google.com/go/storage/copy.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/copy.go
@@ -81,9 +81,6 @@ func (c *Copier) Run(ctx context.Context) (attrs *Obje
 // Run performs the copy.
 func (c *Copier) Run(ctx context.Context) (attrs *ObjectAttrs, err error) {
 	// Record the destination bucket and object on the span, consistent with gcp.resource.destination.*.
-	ctx, _ = startSpanWithObject(ctx, c.dst.c, c.dst.bucket, c.dst.object, "Copier.Run")
-	defer func() { endSpan(ctx, err) }()
-
 	if err := c.src.validate(); err != nil {
 		return nil, err
 	}
@@ -184,9 +181,6 @@ func (c *Composer) Run(ctx context.Context) (attrs *Ob
 // Run performs the compose operation.
 func (c *Composer) Run(ctx context.Context) (attrs *ObjectAttrs, err error) {
 	// Record the destination bucket and object on the span, consistent with gcp.resource.destination.*.
-	ctx, _ = startSpanWithObject(ctx, c.dst.c, c.dst.bucket, c.dst.object, "Composer.Run")
-	defer func() { endSpan(ctx, err) }()
-
 	if err := c.dst.validate(); err != nil {
 		return nil, err
 	}
