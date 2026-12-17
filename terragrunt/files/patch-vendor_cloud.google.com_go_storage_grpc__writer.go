--- vendor/cloud.google.com/go/storage/grpc_writer.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/grpc_writer.go
@@ -458,7 +458,6 @@ func (w *gRPCWriter) pickBufferSender() gRPCBidiWriteB
 	}
 	// Resumable write semantics
 	// Attach the aligned chunk size so attemptStatsHandler can record Storage.UploadChunk spans.
-	w.preRunCtx = withUploadChunkSize(w.preRunCtx, w.chunkSize)
 	return w.newGRPCResumableBidiWriteBufferSender()
 }
 
@@ -1607,7 +1606,6 @@ func (s *gRPCResumableBidiWriteBufferSender) connect(c
 		cs.completions <- gRPCBidiWriteCompletion{flushOffset: q.GetPersistedSize()}
 	}
 	// Record the upload ID for both new and resumed uploads.
-	recordUploadID(ctx, s.upid)
 
 	var rotate atomic.Bool
 
