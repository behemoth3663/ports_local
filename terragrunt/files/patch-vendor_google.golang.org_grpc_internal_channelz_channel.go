--- vendor/google.golang.org/grpc/internal/channelz/channel.go.orig	2026-12-19 22:24:57 UTC
+++ vendor/google.golang.org/grpc/internal/channelz/channel.go
@@ -38,7 +38,6 @@ type Channel struct {
 	nestedChans map[int64]string
 	subChans    map[int64]string
 	Parent      *Channel
-	trace       *ChannelTrace
 	// traceRefCount is the number of trace events that reference this channel.
 	// Non-zero traceRefCount means the trace of this channel cannot be deleted.
 	traceRefCount int32
@@ -82,10 +81,8 @@ func (c *Channel) NestedChans() map[int64]string {
 }
 
 // Trace returns a copy of the Channel's trace data.
-func (c *Channel) Trace() *ChannelTrace {
-	db.mu.RLock()
-	defer db.mu.RUnlock()
-	return c.trace.copy()
+func (c *Channel) Trace() any {
+	return nil
 }
 
 // ChannelMetrics holds connectivity state, target and call metrics for the
@@ -245,11 +242,10 @@ func (c *Channel) deleteSelfIfReady() {
 		return
 	}
 	db.deleteEntry(c.ID)
-	c.trace.clear()
 }
 
-func (c *Channel) getChannelTrace() *ChannelTrace {
-	return c.trace
+func (c *Channel) getChannelTrace() any {
+	return nil
 }
 
 func (c *Channel) incrTraceRefCount() {
