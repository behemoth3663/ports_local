--- vendor/cloud.google.com/go/storage/grpc_reader_multi_range.go.orig	2026-12-17 20:33:23 UTC
+++ vendor/cloud.google.com/go/storage/grpc_reader_multi_range.go
@@ -1392,7 +1392,6 @@ func (s *bidiReadStreamSession) receiveLoop() {
 				databufs: databufs,
 			}
 			err = decoder.readFullObjectResponse()
-			recordBidiReadPayload(s.stream, decoder, err)
 			if err == nil && !s.params.disableMRDReadChecksum {
 				decoder.verifyChecksums()
 			}
