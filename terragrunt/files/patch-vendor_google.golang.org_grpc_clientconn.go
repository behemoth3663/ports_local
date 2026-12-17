--- vendor/google.golang.org/grpc/clientconn.go.orig	2026-12-19 22:24:57 UTC
+++ vendor/google.golang.org/grpc/clientconn.go
@@ -360,17 +360,6 @@ func (cc *ClientConn) addTraceEvent(msg string) {
 // addTraceEvent is a helper method to add a trace event on the channel. If the
 // channel is a nested one, the same event is also added on the parent channel.
 func (cc *ClientConn) addTraceEvent(msg string) {
-	ted := &channelz.TraceEvent{
-		Desc:     fmt.Sprintf("Channel %s", msg),
-		Severity: channelz.CtInfo,
-	}
-	if cc.dopts.channelzParent != nil {
-		ted.Parent = &channelz.TraceEvent{
-			Desc:     fmt.Sprintf("Nested channel(id:%d) %s", cc.channelz.ID, msg),
-			Severity: channelz.CtInfo,
-		}
-	}
-	channelz.AddTraceEvent(logger, cc.channelz, 1, ted)
 }
 
 type idler ClientConn
@@ -918,15 +907,6 @@ func (cc *ClientConn) newAddrConnLocked(addrs []resolv
 	// we connect to different addresses.
 	ac.channelz.ChannelMetrics.Target.Store(&addrs[0].Addr)
 
-	channelz.AddTraceEvent(logger, ac.channelz, 0, &channelz.TraceEvent{
-		Desc:     "Subchannel created",
-		Severity: channelz.CtInfo,
-		Parent: &channelz.TraceEvent{
-			Desc:     fmt.Sprintf("Subchannel(id:%d) created", ac.channelz.ID),
-			Severity: channelz.CtInfo,
-		},
-	})
-
 	// Track ac in cc. This needs to be done before any getTransport(...) is called.
 	cc.conns[ac] = struct{}{}
 	return ac, nil
@@ -1698,14 +1678,6 @@ func (ac *addrConn) tearDown(err error) {
 	ac.cancel()
 	ac.curAddr = resolver.Address{}
 
-	channelz.AddTraceEvent(logger, ac.channelz, 0, &channelz.TraceEvent{
-		Desc:     "Subchannel deleted",
-		Severity: channelz.CtInfo,
-		Parent: &channelz.TraceEvent{
-			Desc:     fmt.Sprintf("Subchannel(id:%d) deleted", ac.channelz.ID),
-			Severity: channelz.CtInfo,
-		},
-	})
 	// TraceEvent needs to be called before RemoveEntry, as TraceEvent may add
 	// trace reference to the entity being deleted, and thus prevent it from
 	// being deleted right away.
