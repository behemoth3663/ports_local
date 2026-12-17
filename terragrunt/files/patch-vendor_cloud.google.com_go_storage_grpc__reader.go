--- vendor/cloud.google.com/go/storage/grpc_reader.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/grpc_reader.go
@@ -83,9 +83,6 @@ func (c *grpcStorageClient) NewRangeReaderReadObject(c
 
 // NewRangeReaderReadObject is the legacy (non-bidi) implementation of reads.
 func (c *grpcStorageClient) NewRangeReaderReadObject(ctx context.Context, params *newRangeReaderParams, opts ...storageOption) (r *Reader, err error) {
-	ctx, _ = startSpan(ctx, "grpcStorageClient.NewRangeReaderReadObject", rpcSystemGRPCOpt)
-	defer func() { endSpan(ctx, err) }()
-
 	s := callSettings(c.settings, opts...)
 
 	s.gax = append(s.gax, gax.WithGRPCOptions(
@@ -157,7 +154,6 @@ func (c *grpcStorageClient) NewRangeReaderReadObject(c
 				databufs: databufs,
 			}
 			err = decoder.readFullObjectResponse()
-			recordReadObjectPayload(stream, decoder, err)
 			return err
 		}
 
@@ -573,7 +569,6 @@ func (r *gRPCReadObjectReader) recv() error {
 
 	r.currMsg = &readObjectResponseDecoder{databufs: databufs}
 	err = r.currMsg.readFullObjectResponse()
-	recordReadObjectPayload(r.stream, r.currMsg, err)
 	return err
 }
 
