--- vendor/google.golang.org/grpc/stream.go.orig	2026-12-17 20:33:24 UTC
+++ vendor/google.golang.org/grpc/stream.go
@@ -566,21 +566,6 @@ func (cs *clientStream) newAttemptLocked(isTransparent
 		})
 	}
 
-	var trInfo *traceInfo
-	if EnableTracing {
-		trInfo = &traceInfo{
-			tr: newTrace("grpc.Sent."+methodFamily(method), method),
-			firstLine: firstLine{
-				client: true,
-			},
-		}
-		if deadline, ok := ctx.Deadline(); ok {
-			trInfo.firstLine.deadline = time.Until(deadline)
-		}
-		trInfo.tr.LazyLog(&trInfo.firstLine, false)
-		ctx = newTraceContext(ctx, trInfo.tr)
-	}
-
 	if cs.cc.parsedTarget.URL.Scheme == internal.GRPCResolverSchemeExtraMetadata {
 		// Add extra metadata (metadata that will be added by transport) to context
 		// so the balancer can see them.
@@ -595,7 +580,6 @@ func (cs *clientStream) newAttemptLocked(isTransparent
 		cs:             cs,
 		decompressorV0: cs.cc.dopts.dc,
 		statsHandler:   sh,
-		trInfo:         trInfo,
 	}, nil
 }
 
@@ -612,9 +596,6 @@ func (a *csAttempt) getTransport() error {
 		}
 		return err
 	}
-	if a.trInfo != nil {
-		a.trInfo.firstLine.SetRemoteAddr(a.transport.Peer().Addr)
-	}
 	if pick.blocked && a.statsHandler != nil {
 		a.statsHandler.HandleRPC(a.ctx, &stats.DelayedPickComplete{})
 	}
@@ -765,7 +746,6 @@ type csAttempt struct {
 	// trInfo may be nil (if EnableTracing is false).
 	// trInfo.tr is set when created (if EnableTracing is true),
 	// and cleared when the finish method is called.
-	trInfo *traceInfo
 
 	statsHandler stats.Handler
 	beginTime    time.Time
@@ -1252,13 +1232,6 @@ func (a *csAttempt) sendMsg(m any, hdr []byte, payld m
 
 func (a *csAttempt) sendMsg(m any, hdr []byte, payld mem.BufferSlice, dataLength, payloadLength int) error {
 	cs := a.cs
-	if a.trInfo != nil {
-		a.mu.Lock()
-		if a.trInfo.tr != nil {
-			a.trInfo.tr.LazyLog(&payload{sent: true, msg: m}, true)
-		}
-		a.mu.Unlock()
-	}
 	if err := a.transportStream.Write(hdr, payld, &transport.WriteOptions{Last: !cs.desc.ClientStreams}); err != nil {
 		return io.EOF
 	}
@@ -1310,13 +1283,6 @@ func (a *csAttempt) recvMsg(m any, payInfo *payloadInf
 		return toRPCErr(err)
 	}
 	cs.receivedFirstMsg = true
-	if a.trInfo != nil {
-		a.mu.Lock()
-		if a.trInfo.tr != nil {
-			a.trInfo.tr.LazyLog(&payload{sent: false, msg: m}, true)
-		}
-		a.mu.Unlock()
-	}
 	if a.statsHandler != nil {
 		a.statsHandler.HandleRPC(a.ctx, &stats.InPayload{
 			Client:           true,
@@ -1369,16 +1335,6 @@ func (a *csAttempt) finish(err error) {
 			Error:     err,
 		})
 	}
-	if a.trInfo != nil && a.trInfo.tr != nil {
-		if err == nil {
-			a.trInfo.tr.LazyPrintf("RPC: [OK]")
-		} else {
-			a.trInfo.tr.LazyPrintf("RPC: [%v]", err)
-			a.trInfo.tr.SetError()
-		}
-		a.trInfo.tr.Finish()
-		a.trInfo.tr = nil
-	}
 	a.mu.Unlock()
 }
 
@@ -1750,7 +1706,6 @@ type serverStream struct {
 
 	// mu guards trInfo.tr after the service handler runs.
 	mu     sync.Mutex
-	trInfo *traceInfo
 
 	statsHandler stats.Handler
 
@@ -1818,18 +1773,6 @@ func (ss *serverStream) SendMsg(m any) (err error) {
 
 func (ss *serverStream) SendMsg(m any) (err error) {
 	defer func() {
-		if ss.trInfo != nil {
-			ss.mu.Lock()
-			if ss.trInfo.tr != nil {
-				if err == nil {
-					ss.trInfo.tr.LazyLog(&payload{sent: true, msg: m}, true)
-				} else {
-					ss.trInfo.tr.LazyLog(&fmtStringer{"%v", []any{err}}, true)
-					ss.trInfo.tr.SetError()
-				}
-			}
-			ss.mu.Unlock()
-		}
 		if err != nil && err != io.EOF {
 			st, _ := status.FromError(toRPCErr(err))
 			ss.s.WriteStatus(st)
@@ -1901,18 +1844,6 @@ func (ss *serverStream) RecvMsg(m any) (err error) {
 
 func (ss *serverStream) RecvMsg(m any) (err error) {
 	defer func() {
-		if ss.trInfo != nil {
-			ss.mu.Lock()
-			if ss.trInfo.tr != nil {
-				if err == nil {
-					ss.trInfo.tr.LazyLog(&payload{sent: false, msg: m}, true)
-				} else if err != io.EOF {
-					ss.trInfo.tr.LazyLog(&fmtStringer{"%v", []any{err}}, true)
-					ss.trInfo.tr.SetError()
-				}
-			}
-			ss.mu.Unlock()
-		}
 		if err != nil && err != io.EOF {
 			st, _ := status.FromError(toRPCErr(err))
 			ss.s.WriteStatus(st)
