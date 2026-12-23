--- vendor/google.golang.org/grpc/internal/channelz/channelmap.go.orig	2026-12-19 22:24:57 UTC
+++ vendor/google.golang.org/grpc/internal/channelz/channelmap.go
@@ -22,7 +22,6 @@ import (
 	"fmt"
 	"sort"
 	"sync"
-	"time"
 )
 
 // entry represents a node in the channelz database.
@@ -82,7 +81,6 @@ func (c *channelMap) addChannel(id int64, cn *Channel,
 func (c *channelMap) addChannel(id int64, cn *Channel, isTopChannel bool, pid int64) {
 	c.mu.Lock()
 	defer c.mu.Unlock()
-	cn.trace.cm = c
 	c.channels[id] = cn
 	if isTopChannel {
 		c.topLevelChannels[id] = struct{}{}
@@ -96,7 +94,6 @@ func (c *channelMap) addSubChannel(id int64, sc *SubCh
 func (c *channelMap) addSubChannel(id int64, sc *SubChannel, pid int64) {
 	c.mu.Lock()
 	defer c.mu.Unlock()
-	sc.trace.cm = c
 	c.subChannels[id] = sc
 	if p := c.channels[pid]; p != nil {
 		p.addChild(id, sc)
@@ -130,7 +127,6 @@ type tracedChannel interface {
 // tracedChannel represents tracing operations which are present on both
 // channels and subChannels.
 type tracedChannel interface {
-	getChannelTrace() *ChannelTrace
 	incrTraceRefCount()
 	decrTraceRefCount()
 	getRefName() string
@@ -186,38 +182,6 @@ func (c *channelMap) deleteEntry(id int64) entry {
 		return v
 	}
 	return &dummyEntry{idNotFound: id}
-}
-
-func (c *channelMap) traceEvent(id int64, desc *TraceEvent) {
-	c.mu.Lock()
-	defer c.mu.Unlock()
-	child := c.findEntry(id)
-	childTC, ok := child.(tracedChannel)
-	if !ok {
-		return
-	}
-	childTC.getChannelTrace().append(&traceEvent{Desc: desc.Desc, Severity: desc.Severity, Timestamp: time.Now()})
-	if desc.Parent != nil {
-		parent := c.findEntry(child.getParentID())
-		var chanType RefChannelType
-		switch child.(type) {
-		case *Channel:
-			chanType = RefChannel
-		case *SubChannel:
-			chanType = RefSubChannel
-		}
-		if parentTC, ok := parent.(tracedChannel); ok {
-			parentTC.getChannelTrace().append(&traceEvent{
-				Desc:      desc.Parent.Desc,
-				Severity:  desc.Parent.Severity,
-				Timestamp: time.Now(),
-				RefID:     id,
-				RefName:   childTC.getRefName(),
-				RefType:   chanType,
-			})
-			childTC.incrTraceRefCount()
-		}
-	}
 }
 
 type int64Slice []int64
