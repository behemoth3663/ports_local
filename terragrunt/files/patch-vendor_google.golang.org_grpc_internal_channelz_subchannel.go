--- vendor/google.golang.org/grpc/internal/channelz/subchannel.go.orig	2026-09-17 20:03:25 UTC
+++ vendor/google.golang.org/grpc/internal/channelz/subchannel.go
@@ -33,7 +33,6 @@ type SubChannel struct {
 	closeCalled   bool
 	sockets       map[int64]string
 	parent        *Channel
-	trace         *ChannelTrace
 	traceRefCount int32
 
 	ChannelMetrics ChannelMetrics
@@ -55,10 +54,8 @@ func (sc *SubChannel) Sockets() map[int64]string {
 }
 
 // Trace returns a copy of the ChannelTrace associated with the SubChannel.
-func (sc *SubChannel) Trace() *ChannelTrace {
-	db.mu.RLock()
-	defer db.mu.RUnlock()
-	return sc.trace.copy()
+func (sc *SubChannel) Trace() any {
+	return nil
 }
 
 func (sc *SubChannel) addChild(id int64, e entry) {
@@ -128,11 +125,10 @@ func (sc *SubChannel) deleteSelfIfReady() {
 		return
 	}
 	db.deleteEntry(sc.ID)
-	sc.trace.clear()
 }
 
-func (sc *SubChannel) getChannelTrace() *ChannelTrace {
-	return sc.trace
+func (sc *SubChannel) getChannelTrace() any {
+	return nil
 }
 
 func (sc *SubChannel) incrTraceRefCount() {
