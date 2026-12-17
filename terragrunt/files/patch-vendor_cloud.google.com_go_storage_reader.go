--- vendor/cloud.google.com/go/storage/reader.go.orig	2026-12-17 19:58:27 UTC
+++ vendor/cloud.google.com/go/storage/reader.go
@@ -25,10 +25,6 @@ import (
 	"sync"
 	"sync/atomic"
 	"time"
-
-	"go.opentelemetry.io/otel/attribute"
-	"go.opentelemetry.io/otel/metric"
-	"go.opentelemetry.io/otel/trace"
 )
 
 var crc32cTable = crc32.MakeTable(crc32.Castagnoli)
@@ -129,9 +125,6 @@ func (o *ObjectHandle) NewRangeReader(ctx context.Cont
 	if offset == 0 && length < 0 {
 		readMode = "full"
 	}
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.Reader",
-		trace.WithAttributes(attribute.String("gcp.storage.read.mode", readMode)))
-	defer func() { endSpan(ctx, err) }()
 
 	if err := o.validate(); err != nil {
 		return nil, err
@@ -275,14 +268,6 @@ func (o *ObjectHandle) NewMultiRangeDownloader(ctx con
 func (o *ObjectHandle) NewMultiRangeDownloader(ctx context.Context, opts ...MRDOption) (mrd *MultiRangeDownloader, err error) {
 	// This span covers the life of the MRD. It is closed via the context
 	// in MultiRangeDownloader.Close.
-	var spanCtx context.Context
-	spanCtx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.MultiRangeDownloader",
-		trace.WithAttributes(attribute.String("gcp.storage.read.mode", "multi_range")))
-	defer func() {
-		if err != nil {
-			endSpan(spanCtx, err)
-		}
-	}()
 
 	if err := o.validate(); err != nil {
 		return nil, err
@@ -421,7 +406,7 @@ func (r *Reader) Close() error {
 	if r.metricsState != nil {
 		if r.metricsState.metrics != nil {
 			if total := atomic.SwapInt64(&r.bytesRead, 0); total > 0 {
-				r.metricsState.metrics.responseBodySize.Record(r.ctx, total, metric.WithAttributes(attribute.String("rpc.system.name", r.metricsState.getSystemName()), attribute.String("rpc.method", "ReadObject"), attribute.String("server.address", stripPort(r.metricsState.getTarget()))))
+				r.metricsState.metrics.responseBodySize.Record(r.ctx, total)
 			}
 		}
 		if r.metricsState.record != nil {
@@ -596,7 +581,7 @@ func (mrd *MultiRangeDownloader) Close() error {
 	if state := metricsStateFromContext(mrd.impl.getSpanCtx()); state != nil {
 		if state.metrics != nil {
 			if total := mrd.impl.getBytesRead(); total > 0 {
-				state.metrics.responseBodySize.Record(mrd.impl.getSpanCtx(), total, metric.WithAttributes(attribute.String("rpc.system.name", state.getSystemName()), attribute.String("rpc.method", "ReadObject"), attribute.String("server.address", stripPort(state.getTarget()))))
+				state.metrics.responseBodySize.Record(mrd.impl.getSpanCtx(), total)
 			}
 		}
 		if state.record != nil {
