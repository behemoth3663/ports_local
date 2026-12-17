--- vendor/cloud.google.com/go/storage/grpc_client.go.orig	2026-12-17 20:33:23 UTC
+++ vendor/cloud.google.com/go/storage/grpc_client.go
@@ -188,50 +188,6 @@ func newGRPCStorageClient(ctx context.Context, opts ..
 			})))
 	}
 
-	if !config.disableClientMetrics {
-		// Do not fail client creation if enabling metrics fails.
-		if metricsContext, err := enableClientMetrics(ctx, s, config); err == nil {
-			s.metricsContext = metricsContext
-			s.clientOption = append(s.clientOption, metricsContext.clientOpts...)
-		} else {
-			log.Printf("Failed to enable client metrics: %v", err)
-		}
-	}
-
-	var clientMetrics *clientMetrics
-	var metricsCleanup func()
-	metricsEnabled := isOtelMetricsEnabled(&config)
-	tracingEnabled := isOTelTracingDevEnabled()
-	if metricsEnabled || tracingEnabled {
-		authCreds, project := resolveGRPCAuthCredentials(ctx, s)
-		if metricsEnabled {
-			clientMetrics, metricsCleanup = initClientMetrics(ctx, project, &config)
-			if clientMetrics != nil {
-				authCreds = wrapAuthCredentials(authCreds, clientMetrics)
-				unaryInt, streamInt := metricsInterceptors(clientMetrics)
-				s.clientOption = append(s.clientOption,
-					option.WithGRPCDialOption(grpc.WithChainUnaryInterceptor(unaryInt)),
-					option.WithGRPCDialOption(grpc.WithChainStreamInterceptor(streamInt)),
-				)
-				s.clientOption = append(s.clientOption, grpcNetworkMetricsDialOptions("storage.googleapis.com", clientMetrics)...)
-			}
-		}
-		if tracingEnabled {
-			authCreds = wrapAuthCredentialsForTracing(authCreds)
-		}
-		if authCreds != nil {
-			s.clientOption = append(s.clientOption, option.WithAuthCredentials(authCreds))
-		}
-	}
-
-	if metricsCleanup != nil {
-		defer func() {
-			if err != nil {
-				metricsCleanup()
-			}
-		}()
-	}
-
 	var bd *bucketDelayManager
 	if config.readStallTimeoutConfig != nil {
 		drrstConfig := config.readStallTimeoutConfig
@@ -253,8 +209,6 @@ func newGRPCStorageClient(ctx context.Context, opts ..
 	c := &grpcStorageClient{
 		settings:       s,
 		config:         &config,
-		metrics:        clientMetrics,
-		metricsCleanup: metricsCleanup,
 		readStallMgr:   bd,
 		bufferPool:     bufferPool,
 	}
@@ -264,15 +218,6 @@ func newGRPCStorageClient(ctx context.Context, opts ..
 		option.WithGRPCDialOption(grpc.WithChainUnaryInterceptor(ui)),
 		option.WithGRPCDialOption(grpc.WithChainStreamInterceptor(si)),
 	)
-	if isOTelTracingDevEnabled() {
-		// Registered after the transport's OpenTelemetry stats handler so
-		// that it sees the attempt span: both google.golang.org/api/transport/grpc
-		// (dial.go) and cloud.google.com/go/auth/grpctransport (grpctransport.go)
-		// add their otelgrpc handler before the caller's dial options.
-		// See attemptStatsHandler.
-		s.clientOption = append(s.clientOption,
-			option.WithGRPCDialOption(grpc.WithStatsHandler(attemptStatsHandler{})))
-	}
 	c.dpDiag = directPathDiagnostic(ctx, s.clientOption...)
 	g, err := gapic.NewClient(ctx, s.clientOption...)
 	if err != nil {
@@ -702,8 +647,6 @@ func (c *grpcStorageClient) ListObjects(ctx context.Co
 		defer func() { record(err) }()
 		// Add trace span around List API call within the fetch.
 		// Bucket.Objects has no operation span, so gcp.storage.uri is recorded on each per-page ObjectsListCall span.
-		ctx, _ = startSpan(ctx, "grpcStorageClient.ObjectsListCall", withStorageURI(bucket, ""), rpcSystemGRPCOpt)
-		defer func() { endSpan(ctx, err) }()
 		var objects []*storagepb.Object
 		var gitr *gapic.ObjectIterator
 		err = run(ctx, func(ctx context.Context) error {
@@ -1339,9 +1282,6 @@ func (c *grpcStorageClient) NewRangeReader(ctx context
 		return c.NewRangeReaderReadObject(ctx, params, opts...)
 	}
 
-	ctx, _ = startSpan(ctx, "grpcStorageClient.NewRangeReader", rpcSystemGRPCOpt)
-	defer func() { endSpan(ctx, err) }()
-
 	s := callSettings(c.settings, opts...)
 
 	s.gax = append(s.gax, gax.WithGRPCOptions(
@@ -1458,7 +1398,6 @@ func (c *grpcStorageClient) NewRangeReader(ctx context
 				databufs: databufs,
 			}
 			err = decoder.readFullObjectResponse()
-			recordBidiReadPayload(stream, decoder, err)
 			return err
 		}
 
@@ -1985,7 +1924,6 @@ func (r *gRPCReader) recv() error {
 
 	r.currMsg = &readResponseDecoder{databufs: databufs}
 	err = r.currMsg.readFullObjectResponse()
-	recordBidiReadPayload(r.stream, r.currMsg, err)
 	return err
 }
 
