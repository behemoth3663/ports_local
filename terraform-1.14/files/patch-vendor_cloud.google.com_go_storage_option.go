--- vendor/cloud.google.com/go/storage/option.go.orig	2026-09-17 06:22:09 UTC
+++ vendor/cloud.google.com/go/storage/option.go
@@ -19,9 +19,7 @@ import (
 	"strconv"
 	"time"
 
-	"cloud.google.com/go/storage/experimental"
 	storageinternal "cloud.google.com/go/storage/internal"
-	"go.opentelemetry.io/otel/sdk/metric"
 	"google.golang.org/api/option"
 	"google.golang.org/api/option/internaloption"
 )
@@ -37,14 +35,10 @@ func init() {
 
 func init() {
 	// initialize experimental options
-	storageinternal.WithMetricExporter = withMetricExporter
 	storageinternal.WithMetricInterval = withMetricInterval
-	storageinternal.WithMeterProvider = withMeterProvider
-	storageinternal.WithReadStallTimeout = withReadStallTimeout
 	storageinternal.WithDirectConnectivityEnforced = withDirectConnectivityEnforced
 	storageinternal.WithOtelMetrics = withOtelMetrics
 	storageinternal.WithOtelDebugMetrics = withOtelDebugMetrics
-	storageinternal.WithBufferPool = withBufferPool
 }
 
 // getDynamicReadReqIncreaseRateFromEnv returns the value set in the env variable.
@@ -84,15 +78,10 @@ type storageConfig struct {
 	disableClientMetrics   bool
 	enableOtelMetrics      bool
 	enableOtelDebugMetrics bool
-	metricExporter         *metric.Exporter
 	metricInterval         time.Duration
-	meterProvider          *metric.MeterProvider
-	manualReader           *metric.ManualReader
-	readStallTimeoutConfig *experimental.ReadStallTimeoutConfig
 	grpcBidiReads          bool
 	grpcAppendableUploads  bool
 	grpcDirectPathEnforced bool
-	bufferPool             experimental.BufferPool
 }
 
 // newStorageConfig generates a new storageConfig with all the given
@@ -206,43 +195,25 @@ type withMetricExporterConfig struct {
 type withMetricExporterConfig struct {
 	internaloption.EmbeddableAdapter
 	// exporter override
-	metricExporter *metric.Exporter
 }
 
-func withMetricExporter(ex *metric.Exporter) option.ClientOption {
-	return &withMetricExporterConfig{metricExporter: ex}
-}
-
 func (w *withMetricExporterConfig) ApplyStorageOpt(c *storageConfig) {
-	c.metricExporter = w.metricExporter
 }
 
 type withTestMetricReaderConfig struct {
 	internaloption.EmbeddableAdapter
 	// reader override
-	metricReader *metric.ManualReader
 }
 
 type withMeterProviderConfig struct {
 	internaloption.EmbeddableAdapter
 	// meter provider override
-	meterProvider *metric.MeterProvider
 }
 
-func withMeterProvider(provider *metric.MeterProvider) option.ClientOption {
-	return &withMeterProviderConfig{meterProvider: provider}
-}
-
 func (w *withMeterProviderConfig) ApplyStorageOpt(c *storageConfig) {
-	c.meterProvider = w.meterProvider
 }
 
-func withTestMetricReader(ex *metric.ManualReader) option.ClientOption {
-	return &withTestMetricReaderConfig{metricReader: ex}
-}
-
 func (w *withTestMetricReaderConfig) ApplyStorageOpt(c *storageConfig) {
-	c.manualReader = w.metricReader
 }
 
 // WithReadStallTimeout is an option that may be passed to [NewClient].
@@ -252,31 +223,12 @@ func (w *withTestMetricReaderConfig) ApplyStorageOpt(c
 //
 // This is only supported for the read operation and that too for http(XML) client.
 // Grpc read-operation will be supported soon.
-func withReadStallTimeout(rstc *experimental.ReadStallTimeoutConfig) option.ClientOption {
-	// TODO (raj-prince): To keep separate dynamicDelay instance for different BucketHandle.
-	// Currently, dynamicTimeout is kept at the client and hence shared across all the
-	// BucketHandle, which is not the ideal state. As latency depends on location of VM
-	// and Bucket, and read latency of different buckets may lie in different range.
-	// Hence having a separate dynamicTimeout instance at BucketHandle level will
-	// be better
-	if rstc.Min == time.Duration(0) {
-		rstc.Min = defaultDynamicReadReqMinTimeout
-	}
-	if rstc.TargetPercentile == 0 {
-		rstc.TargetPercentile = defaultTargetPercentile
-	}
-	return &withReadStallTimeoutConfig{
-		readStallTimeoutConfig: rstc,
-	}
-}
 
 type withReadStallTimeoutConfig struct {
 	internaloption.EmbeddableAdapter
-	readStallTimeoutConfig *experimental.ReadStallTimeoutConfig
 }
 
 func (wrstc *withReadStallTimeoutConfig) ApplyStorageOpt(config *storageConfig) {
-	config.readStallTimeoutConfig = wrstc.readStallTimeoutConfig
 }
 
 // WithGRPCBidiReads provides an [option.ClientOption] that may be passed to
@@ -345,15 +297,9 @@ func (w *withOtelDebugMetricsConfig) ApplyStorageOpt(c
 // uploads. It backs [cloud.google.com/go/storage/experimental.WithBufferPool].
 //
 // This option is not supported at the moment.
-func withBufferPool(pool experimental.BufferPool) option.ClientOption {
-	return &withBufferPoolConfig{pool: pool}
-}
-
 type withBufferPoolConfig struct {
 	internaloption.EmbeddableAdapter
-	pool experimental.BufferPool
 }
 
 func (w *withBufferPoolConfig) ApplyStorageOpt(c *storageConfig) {
-	c.bufferPool = w.pool
 }
