--- vendor/cloud.google.com/go/storage/storage.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/storage.go
@@ -43,17 +43,12 @@ import (
 	"cloud.google.com/go/storage/internal"
 	"cloud.google.com/go/storage/internal/apiv2/storagepb"
 	"github.com/googleapis/gax-go/v2"
-	"go.opentelemetry.io/otel/attribute"
-	"go.opentelemetry.io/otel/sdk/metric"
-	"go.opentelemetry.io/otel/sdk/metric/metricdata"
 	"google.golang.org/api/googleapi"
 	"google.golang.org/api/option"
 	"google.golang.org/api/option/internaloption"
 	raw "google.golang.org/api/storage/v1"
 	htransport "google.golang.org/api/transport/http"
 	"google.golang.org/grpc/codes"
-	"google.golang.org/grpc/experimental/stats"
-	"google.golang.org/grpc/stats/opentelemetry"
 	"google.golang.org/grpc/status"
 	"google.golang.org/protobuf/proto"
 	"google.golang.org/protobuf/reflect/protoreflect"
@@ -132,10 +127,6 @@ type Client struct {
 	grpcAppendableUploads bool
 
 	bucketMetadataCache *bucketMetadataCache
-
-	// rpcSystem is the OTel rpc.system.name span attribute for this client's
-	// transport (rpcSystemHTTP or rpcSystemGRPC).
-	rpcSystem attribute.KeyValue
 }
 
 // credsJSON returns the raw JSON of the Client's creds and true, or an empty slice
@@ -252,11 +243,7 @@ func NewClient(ctx context.Context, opts ...option.Cli
 		xmlHost:   u.Host,
 		creds:     creds,
 		tc:        tcWrapped,
-		rpcSystem: rpcSystemHTTP,
 	}
-	if isACOEnabled() {
-		c.bucketMetadataCache = newBucketMetadataCache(defaultBucketMetadataCacheLimit, c.tc)
-	}
 	return c, nil
 }
 
@@ -288,11 +275,7 @@ func NewGRPCClient(ctx context.Context, opts ...option
 	c := &Client{
 		tc:                    tcWrapped,
 		grpcAppendableUploads: tc.config.grpcAppendableUploads,
-		rpcSystem:             rpcSystemGRPC,
 	}
-	if isACOEnabled() {
-		c.bucketMetadataCache = newBucketMetadataCache(defaultBucketMetadataCacheLimit, c.tc)
-	}
 	return c, nil
 }
 
@@ -306,24 +289,7 @@ func CheckDirectConnectivitySupported(ctx context.Cont
 //
 // You can pass in [option.ClientOption] you plan on passing to [NewGRPCClient]
 func CheckDirectConnectivitySupported(ctx context.Context, bucket string, opts ...option.ClientOption) error {
-	view := metric.NewView(
-		metric.Instrument{
-			Name: "grpc.client.attempt.duration",
-			Kind: metric.InstrumentKindHistogram,
-		},
-		metric.Stream{AttributeFilter: attribute.NewAllowKeysFilter("grpc.lb.locality")},
-	)
-	mr := metric.NewManualReader()
-	provider := metric.NewMeterProvider(metric.WithReader(mr), metric.WithView(view))
-	// Provider handles shutting down ManualReader
-	defer provider.Shutdown(ctx)
-	mo := opentelemetry.MetricsOptions{
-		MeterProvider:  provider,
-		Metrics:        stats.NewMetrics("grpc.client.attempt.duration"),
-		OptionalLabels: []string{"grpc.lb.locality"},
-	}
-	combinedOpts := append(opts, WithDisabledClientMetrics(), option.WithGRPCDialOption(opentelemetry.DialOption(opentelemetry.Options{MetricsOptions: mo})))
-	client, err := NewGRPCClient(ctx, combinedOpts...)
+	client, err := NewGRPCClient(ctx, opts...)
 	if err != nil {
 		return fmt.Errorf("storage.NewGRPCClient: %w", err)
 	}
@@ -331,25 +297,7 @@ func CheckDirectConnectivitySupported(ctx context.Cont
 	if _, err = client.Bucket(bucket).Attrs(ctx); err != nil {
 		return fmt.Errorf("Bucket.Attrs: %w", err)
 	}
-	// Call manual reader to collect metric
-	rm := metricdata.ResourceMetrics{}
-	if err = mr.Collect(context.Background(), &rm); err != nil {
-		return fmt.Errorf("ManualReader.Collect: %w", err)
-	}
-	for _, sm := range rm.ScopeMetrics {
-		for _, m := range sm.Metrics {
-			if m.Name == "grpc.client.attempt.duration" {
-				hist := m.Data.(metricdata.Histogram[float64])
-				for _, d := range hist.DataPoints {
-					v, present := d.Attributes.Value("grpc.lb.locality")
-					if present && v.AsString() != "" && v.AsString() != "{}" {
-						return nil
-					}
-				}
-			}
-		}
-	}
-	return errors.New("storage: direct connectivity not detected")
+	return nil
 }
 
 // Close closes the Client.
@@ -1078,9 +1026,6 @@ func (o *ObjectHandle) Attrs(ctx context.Context) (att
 // Attrs returns meta information about the object.
 // ErrObjectNotExist will be returned if the object is not found.
 func (o *ObjectHandle) Attrs(ctx context.Context) (attrs *ObjectAttrs, err error) {
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.Attrs")
-	defer func() { endSpan(ctx, err) }()
-
 	if err := o.validate(); err != nil {
 		return nil, err
 	}
@@ -1092,9 +1037,6 @@ func (o *ObjectHandle) Update(ctx context.Context, uat
 // ObjectAttrsToUpdate docs for details on treatment of zero values.
 // ErrObjectNotExist will be returned if the object is not found.
 func (o *ObjectHandle) Update(ctx context.Context, uattrs ObjectAttrsToUpdate) (oa *ObjectAttrs, err error) {
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.Update")
-	defer func() { endSpan(ctx, err) }()
-
 	if err := o.validate(); err != nil {
 		return nil, err
 	}
@@ -1170,8 +1112,6 @@ func (o *ObjectHandle) Delete(ctx context.Context) (er
 
 // Delete deletes the single specified object.
 func (o *ObjectHandle) Delete(ctx context.Context) (err error) {
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.Delete")
-	defer func() { endSpan(ctx, err) }()
 	if err := o.validate(); err != nil {
 		return err
 	}
@@ -1292,7 +1232,6 @@ func (o *ObjectHandle) NewWriter(ctx context.Context) 
 // It is the caller's responsibility to call Close when writing is done. To
 // stop writing without saving the data, cancel the context.
 func (o *ObjectHandle) NewWriter(ctx context.Context) *Writer {
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.Writer")
 	return &Writer{
 		ctx:         ctx,
 		o:           o,
@@ -1327,12 +1266,6 @@ func (o *ObjectHandle) NewWriterFromAppendableObject(c
 // NewWriterFromAppendableObject is supported only for gRPC clients and only for
 // objects which were created append semantics and not finalized.
 func (o *ObjectHandle) NewWriterFromAppendableObject(ctx context.Context, opts *AppendableWriterOpts) (_ *Writer, _ int64, err error) {
-	ctx, _ = startSpanWithObject(ctx, o.c, o.bucket, o.object, "Object.WriterFromAppendableObject")
-	defer func() {
-		if err != nil {
-			endSpan(ctx, err)
-		}
-	}()
 	if o.gen < 0 {
 		return nil, 0, errors.New("storage: ObjectHandle.Generation must be set to use NewWriterFromAppendableObject")
 	}
