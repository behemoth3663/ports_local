--- vendor/cloud.google.com/go/storage/writer.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/writer.go
@@ -25,8 +25,6 @@ import (
 	"time"
 	"unicode/utf8"
 
-	"go.opentelemetry.io/otel/attribute"
-	"go.opentelemetry.io/otel/metric"
 )
 
 // Interface internalWriter wraps low-level implementations which may vary
@@ -467,7 +465,7 @@ func (w *Writer) markClosed(err error) error {
 
 	if state := metricsStateFromContext(w.ctx); state != nil {
 		if state.metrics != nil && total > 0 {
-			state.metrics.requestBodySize.Record(w.ctx, total, metric.WithAttributes(attribute.String("rpc.system.name", state.getSystemName()), attribute.String("rpc.method", "WriteObject"), attribute.String("server.address", stripPort(state.getTarget()))))
+			state.metrics.requestBodySize.Record(w.ctx, total)
 		}
 		if state.record != nil {
 			state.record(closingErr)
@@ -475,15 +473,12 @@ func (w *Writer) markClosed(err error) error {
 	}
 	// Update write mode on close once it is known whether the payload fit in a
 	// single chunk (oneshot) or used a resumable session.
-	recordWriterTraceAttributes(w.ctx, w)
-	endSpan(w.ctx, closingErr)
 	return closingErr
 }
 
 func (w *Writer) openWriter() (err error) {
 	// Record initial write mode before validation so spans on failed opens still
 	// carry the configured attribute.
-	recordWriterTraceAttributes(w.ctx, w)
 	if err := w.validateWriteAttrs(); err != nil {
 		return err
 	}
@@ -496,7 +491,7 @@ func (w *Writer) openWriter() (err error) {
 	isIdempotent = isIdempotent || w.Append && w.o.gen > 0
 	opts := makeStorageOpts(isIdempotent, w.o.retry, w.o.userProject)
 	params := &openWriterParams{
-		ctx:                  withWriterBytes(w.ctx, &w.bytesWritten),
+		ctx:                  w.ctx,
 		chunkSize:            w.ChunkSize,
 		chunkRetryDeadline:   w.ChunkRetryDeadline,
 		chunkTransferTimeout: w.ChunkTransferTimeout,
