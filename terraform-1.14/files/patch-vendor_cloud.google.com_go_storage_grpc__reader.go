--- vendor/cloud.google.com/go/storage/grpc_reader.go.orig	2026-09-17 06:22:09 UTC
+++ vendor/cloud.google.com/go/storage/grpc_reader.go
@@ -82,9 +82,6 @@ func (c *grpcStorageClient) NewRangeReaderReadObject(c
 
 // NewRangeReaderReadObject is the legacy (non-bidi) implementation of reads.
 func (c *grpcStorageClient) NewRangeReaderReadObject(ctx context.Context, params *newRangeReaderParams, opts ...storageOption) (r *Reader, err error) {
-	ctx, _ = startSpan(ctx, "grpcStorageClient.NewRangeReaderReadObject")
-	defer func() { endSpan(ctx, err) }()
-
 	s := callSettings(c.settings, opts...)
 
 	s.gax = append(s.gax, gax.WithGRPCOptions(
