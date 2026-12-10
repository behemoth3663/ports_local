--- vendor/google.golang.org/grpc/server.go.orig	2026-09-17 20:03:25 UTC
+++ vendor/google.golang.org/grpc/server.go
@@ -27,7 +27,6 @@ import (
 	"net"
 	"net/http"
 	"reflect"
-	"runtime"
 	"runtime/pprof"
 	"strings"
 	"sync"
@@ -138,7 +137,6 @@ type Server struct {
 	drain    bool
 	cv       *sync.Cond              // signaled when connections close for GracefulStop
 	services map[string]*serviceInfo // service name -> service info
-	events   traceEventLog
 
 	quit               *grpcsync.Event
 	done               *grpcsync.Event
@@ -730,10 +728,6 @@ func NewServer(opt ...ServerOption) *Server {
 	chainUnaryServerInterceptors(s)
 	chainStreamServerInterceptors(s)
 	s.cv = sync.NewCond(&s.mu)
-	if EnableTracing {
-		_, file, line, _ := runtime.Caller(1)
-		s.events = newTraceEventLog("grpc.Server", fmt.Sprintf("%s:%d", file, line))
-	}
 
 	if s.opts.numServerWorkers > 0 {
 		s.initServerWorkers()
@@ -746,17 +740,11 @@ func (s *Server) printf(format string, a ...any) {
 // printf records an event in s's event log, unless s has been stopped.
 // REQUIRES s.mu is held.
 func (s *Server) printf(format string, a ...any) {
-	if s.events != nil {
-		s.events.Printf(format, a...)
-	}
 }
 
 // errorf records an error in s's event log, unless s has been stopped.
 // REQUIRES s.mu is held.
 func (s *Server) errorf(format string, a ...any) {
-	if s.events != nil {
-		s.events.Errorf(format, a...)
-	}
 }
 
 // ServiceRegistrar wraps a single method that supports service registration. It
@@ -1289,7 +1277,7 @@ func (s *Server) wrapUnaryHandler(md *MethodDesc) Stre
 	}
 }
 
-func (s *Server) processRPC(ctx context.Context, stream *transport.ServerStream, info *serviceInfo, sd *StreamDesc, trInfo *traceInfo) (err error) {
+func (s *Server) processRPC(ctx context.Context, stream *transport.ServerStream, info *serviceInfo, sd *StreamDesc, trInfo any) (err error) {
 	if channelz.IsOn() {
 		s.incrCallsStarted()
 	}
@@ -1312,54 +1300,9 @@ func (s *Server) processRPC(ctx context.Context, strea
 		desc:                  sd,
 		maxReceiveMessageSize: s.opts.maxReceiveMessageSize,
 		maxSendMessageSize:    s.opts.maxSendMessageSize,
-		trInfo:                trInfo,
 		statsHandler:          sh,
 	}
 
-	if sh != nil || trInfo != nil || channelz.IsOn() {
-		// The deferred error handling for tracing, stats handler and channelz are
-		// combined into one function to reduce stack usage -- a defer takes ~56-64
-		// bytes on the stack, so overflowing the stack will require a stack
-		// re-allocation, which is expensive.
-		//
-		// To maintain behavior similar to separate deferred statements, statements
-		// should be executed in the reverse order. That is, tracing first, stats
-		// handler second, and channelz last. Note that panics *within* defers will
-		// lead to different behavior, but that's an acceptable compromise; that
-		// would be undefined behavior territory anyway.
-		defer func() {
-			if trInfo != nil {
-				ss.mu.Lock()
-				if err != nil && err != io.EOF {
-					ss.trInfo.tr.LazyLog(&fmtStringer{"%v", []any{err}}, true)
-					ss.trInfo.tr.SetError()
-				}
-				ss.trInfo.tr.Finish()
-				ss.trInfo.tr = nil
-				ss.mu.Unlock()
-			}
-
-			if sh != nil {
-				end := &stats.End{
-					BeginTime: statsBegin.BeginTime,
-					EndTime:   time.Now(),
-				}
-				if err != nil && err != io.EOF {
-					end.Error = toRPCErr(err)
-				}
-				sh.HandleRPC(ctx, end)
-			}
-
-			if channelz.IsOn() {
-				if err != nil && err != io.EOF {
-					s.incrCallsFailed()
-				} else {
-					s.incrCallsSucceeded()
-				}
-			}
-		}()
-	}
-
 	if ml := binarylog.GetMethodLogger(stream.Method()); ml != nil {
 		ss.binlogs = append(ss.binlogs, ml)
 	}
@@ -1436,9 +1379,6 @@ func (s *Server) processRPC(ctx context.Context, strea
 	}
 
 	if appErr == nil {
-		if trInfo != nil {
-			trInfo.tr.LazyLog(&trInfo.firstLine, false)
-		}
 		var server any
 		if info != nil {
 			server = info.serviceImpl
@@ -1465,12 +1405,6 @@ func (s *Server) processRPC(ctx context.Context, strea
 			appStatus = status.FromContextError(appErr)
 			appErr = appStatus.Err()
 		}
-		if trInfo != nil {
-			ss.mu.Lock()
-			ss.trInfo.tr.LazyLog(stringer(appStatus.Message()), true)
-			ss.trInfo.tr.SetError()
-			ss.mu.Unlock()
-		}
 		if len(ss.binlogs) != 0 {
 			if !ss.serverHeaderBinlogged {
 				if h, _ := ss.s.Header(); h.Len() > 0 {
@@ -1496,11 +1430,6 @@ func (s *Server) processRPC(ctx context.Context, strea
 		}
 		return appErr
 	}
-	if trInfo != nil {
-		ss.mu.Lock()
-		ss.trInfo.tr.LazyLog(stringer("OK"), false)
-		ss.mu.Unlock()
-	}
 	if len(ss.binlogs) != 0 {
 		st := &binarylog.ServerTrailer{
 			Trailer: ss.s.Trailer(),
@@ -1516,22 +1445,11 @@ func (s *Server) processRPC(ctx context.Context, strea
 	return err
 }
 
-func (s *Server) handleMalformedMethodName(stream *transport.ServerStream, ti *traceInfo) {
-	if ti != nil {
-		ti.tr.LazyLog(&fmtStringer{"Malformed method name %q", []any{stream.Method()}}, true)
-		ti.tr.SetError()
-	}
+func (s *Server) handleMalformedMethodName(stream *transport.ServerStream, ti any) {
 	errDesc := fmt.Sprintf("malformed method name: %q", stream.Method())
 	if err := stream.WriteStatus(status.New(codes.Unimplemented, errDesc)); err != nil {
-		if ti != nil {
-			ti.tr.LazyLog(&fmtStringer{"%v", []any{err}}, true)
-			ti.tr.SetError()
-		}
 		channelz.Warningf(logger, s.channelz, "grpc: Server.handleStream failed to write status: %v", err)
 	}
-	if ti != nil {
-		ti.tr.Finish()
-	}
 }
 
 func (s *Server) handleStream(t transport.ServerTransport, stream *transport.ServerStream) {
@@ -1543,30 +1461,15 @@ func (s *Server) handleStream(t transport.ServerTransp
 		ctx = pprof.WithLabels(ctx, pprof.Labels("grpc.method", stream.Method()))
 		pprof.SetGoroutineLabels(ctx)
 	}
-	var ti *traceInfo
-	if EnableTracing {
-		tr := newTrace("grpc.Recv."+methodFamily(stream.Method()), stream.Method())
-		ctx = newTraceContext(ctx, tr)
-		ti = &traceInfo{
-			tr: tr,
-			firstLine: firstLine{
-				client:     false,
-				remoteAddr: t.Peer().Addr,
-			},
-		}
-		if dl, ok := ctx.Deadline(); ok {
-			ti.firstLine.deadline = time.Until(dl)
-		}
-	}
 
 	sm, found := strings.CutPrefix(stream.Method(), "/")
 	if !found {
-		s.handleMalformedMethodName(stream, ti)
+		s.handleMalformedMethodName(stream, nil)
 		return
 	}
 	pos := strings.LastIndex(sm, "/")
 	if pos == -1 {
-		s.handleMalformedMethodName(stream, ti)
+		s.handleMalformedMethodName(stream, nil)
 		return
 	}
 	service := sm[:pos]
@@ -1592,13 +1495,13 @@ func (s *Server) handleStream(t transport.ServerTransp
 	srv, knownService := s.services[service]
 	if knownService {
 		if sd, ok := srv.streams[method]; ok {
-			s.processRPC(ctx, stream, srv, sd, ti)
+			s.processRPC(ctx, stream, srv, sd, nil)
 			return
 		}
 	}
 	// Unknown service, or known server unknown method.
 	if unknownDesc := s.opts.unknownStreamDesc; unknownDesc != nil {
-		s.processRPC(ctx, stream, nil, unknownDesc, ti)
+		s.processRPC(ctx, stream, nil, unknownDesc, nil)
 		return
 	}
 	var errDesc string
@@ -1607,20 +1510,9 @@ func (s *Server) handleStream(t transport.ServerTransp
 	} else {
 		errDesc = fmt.Sprintf("unknown method %v for service %v", method, service)
 	}
-	if ti != nil {
-		ti.tr.LazyPrintf("%s", errDesc)
-		ti.tr.SetError()
-	}
 	if err := stream.WriteStatus(status.New(codes.Unimplemented, errDesc)); err != nil {
-		if ti != nil {
-			ti.tr.LazyLog(&fmtStringer{"%v", []any{err}}, true)
-			ti.tr.SetError()
-		}
 		channelz.Warningf(logger, s.channelz, "grpc: Server.handleStream failed to write status: %v", err)
 	}
-	if ti != nil {
-		ti.tr.Finish()
-	}
 }
 
 // The key to save ServerTransportStream in the context.
@@ -1720,11 +1612,6 @@ func (s *Server) stop(graceful bool) {
 
 	if graceful || s.opts.waitForHandlers {
 		s.handlersWG.Wait()
-	}
-
-	if s.events != nil {
-		s.events.Finish()
-		s.events = nil
 	}
 }
 
