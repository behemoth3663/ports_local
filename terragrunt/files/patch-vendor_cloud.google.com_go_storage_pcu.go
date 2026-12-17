--- vendor/cloud.google.com/go/storage/pcu.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/pcu.go
@@ -161,7 +161,6 @@ func (w *Writer) initPCU(ctx context.Context) error {
 
 	// Ensure PartSize is a multiple of googleapi.MinUploadChunkSize.
 	cfg.PartSize = gRPCChunkSize(cfg.PartSize)
-	recordWriterTraceAttributes(ctx, w)
 
 	if len(w.MD5) > 0 {
 		return errors.New("storage: MD5 checksums are not supported with parallel uploads")
