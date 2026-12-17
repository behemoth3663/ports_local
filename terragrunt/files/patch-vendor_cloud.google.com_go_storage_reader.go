--- vendor/cloud.google.com/go/storage/reader.go.orig	2026-12-19 22:24:56 UTC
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
@@ -125,14 +121,6 @@ func (o *ObjectHandle) NewRangeReader(ctx context.Cont
 func (o *ObjectHandle) NewRangeReader(ctx context.Context, offset, length int64, opts ...ReaderOption) (r *Reader, err error) {
 	// This span covers the life of the reader. It is closed via the context
 	// in Reader.Close.
-	readMode := "range"
-	if offset == 0 && length < 0 {
-		readMode = "full"
-	}
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.Reader",
-		trace.WithAttributes(attribute.String("gcp.storage.read.mode", readMode)))
-	defer func() { endSpan(ctx, err) }()
-
 	if err := o.validate(); err != nil {
 		return nil, err
 	}
@@ -275,14 +263,6 @@ func (o *ObjectHandle) NewMultiRangeDownloader(ctx con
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
@@ -308,10 +288,10 @@ func (o *ObjectHandle) NewMultiRangeDownloader(ctx con
 		opt.apply(params)
 	}
 	if params.minConnections > 1 || params.maxConnections > 1 {
-		spanCtx = addFeatureAttributes(spanCtx, featureMultistreamInMRD)
+		ctx = addFeatureAttributes(ctx, featureMultistreamInMRD)
 	}
 	// This call will return the *MultiRangeDownloader with the .impl field set.
-	return o.c.tc.NewMultiRangeDownloader(spanCtx, params, storageOpts...)
+	return o.c.tc.NewMultiRangeDownloader(ctx, params, storageOpts...)
 }
 
 // decompressiveTranscoding returns true if the request was served decompressed
@@ -421,14 +401,13 @@ func (r *Reader) Close() error {
 	if r.metricsState != nil {
 		if r.metricsState.metrics != nil {
 			if total := atomic.SwapInt64(&r.bytesRead, 0); total > 0 {
-				r.metricsState.metrics.responseBodySize.Record(r.ctx, total, metric.WithAttributes(attribute.String("rpc.system.name", r.metricsState.getSystemName()), attribute.String("rpc.method", "ReadObject"), attribute.String("server.address", stripPort(r.metricsState.getTarget()))))
+				r.metricsState.metrics.responseBodySize.Record(r.ctx, total)
 			}
 		}
 		if r.metricsState.record != nil {
 			r.metricsState.record(err)
 		}
 	}
-	endSpan(r.ctx, err)
 	return err
 }
 
@@ -596,14 +575,13 @@ func (mrd *MultiRangeDownloader) Close() error {
 	if state := metricsStateFromContext(mrd.impl.getSpanCtx()); state != nil {
 		if state.metrics != nil {
 			if total := mrd.impl.getBytesRead(); total > 0 {
-				state.metrics.responseBodySize.Record(mrd.impl.getSpanCtx(), total, metric.WithAttributes(attribute.String("rpc.system.name", state.getSystemName()), attribute.String("rpc.method", "ReadObject"), attribute.String("server.address", stripPort(state.getTarget()))))
+				state.metrics.responseBodySize.Record(mrd.impl.getSpanCtx(), total)
 			}
 		}
 		if state.record != nil {
 			state.record(err)
 		}
 	}
-	endSpan(mrd.impl.getSpanCtx(), err)
 	return err
 }
 
