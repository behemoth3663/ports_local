--- internal/rpcapi/setup.go.orig	2026-04-20 17:54:01 UTC
+++ internal/rpcapi/setup.go
@@ -52,9 +52,7 @@ func (s *setupServer) Handshake(ctx context.Context, r
 	var serverCaps *setup.ServerCapabilities
 	var err error
 	{
-		ctx, span := tracer.Start(ctx, "initialize RPC services")
 		serverCaps, err = s.initOthers(ctx, req, s.stopper)
-		span.End()
 	}
 	s.initOthers = nil // cannot handshake again
 	if err != nil {
