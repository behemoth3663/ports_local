--- vendor/google.golang.org/grpc/internal/channelz/funcs.go.orig	2026-09-17 20:03:25 UTC
+++ vendor/google.golang.org/grpc/internal/channelz/funcs.go
@@ -23,7 +23,6 @@ import (
 
 import (
 	"sync/atomic"
-	"time"
 
 	"google.golang.org/grpc/internal"
 )
@@ -129,7 +128,6 @@ func RegisterChannel(parent *Channel, target string) *
 		nestedChans: make(map[int64]string),
 		subChans:    make(map[int64]string),
 		Parent:      parent,
-		trace:       &ChannelTrace{CreationTime: time.Now(), Events: make([]*traceEvent, 0, getMaxTraceEntry())},
 	}
 	cn.ChannelMetrics.Target.Store(&target)
 	db.addChannel(id, cn, isTopChannel, cn.getParentID())
@@ -156,7 +154,6 @@ func RegisterSubChannel(parent *Channel, ref string) *
 	}
 
 	sc.sockets = make(map[int64]string)
-	sc.trace = &ChannelTrace{CreationTime: time.Now(), Events: make([]*traceEvent, 0, getMaxTraceEntry())}
 	db.addSubChannel(id, sc, parent.ID)
 	return sc
 }
