--- vendor/cloud.google.com/go/storage/http_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/http_client.go
@@ -143,16 +143,10 @@ func newHTTPStorageClient(ctx context.Context, opts ..
 	}
 
 	if creds != nil {
-		tracingEnabled := isOTelTracingDevEnabled()
 		// Wrap in place: htransport.NewClient in NewClient already holds this
 		// pointer, so its transport must observe the wrapped TokenProvider.
 		if clientMetrics != nil {
 			*creds = *wrapAuthCredentials(creds, clientMetrics)
-		}
-		if tracingEnabled {
-			*creds = *wrapAuthCredentialsForTracing(creds)
-		}
-		if clientMetrics != nil || tracingEnabled {
 			s.clientOption = append(s.clientOption, option.WithAuthCredentials(creds))
 		}
 	}
@@ -239,8 +233,7 @@ func (t *trackingTransport) RoundTrip(req *http.Reques
 	if baseRT == nil {
 		baseRT = http.DefaultTransport
 	}
-	// Start a Storage.UploadChunk span if req is a resumable upload chunk request.
-	ctx, isChunk := startHTTPUploadChunkSpan(req.Context(), req.Header)
+	ctx := req.Context()
 
 	features := t.features | featureAttributes(ctx)
 	// Merge all existing headers for this key.
@@ -259,16 +252,8 @@ func (t *trackingTransport) RoundTrip(req *http.Reques
 		} else {
 			outReq.Header.Del(featureTrackerHeaderName)
 		}
-	} else if isChunk {
-		outReq = req.WithContext(ctx)
 	}
 	resp, err := baseRT.RoundTrip(outReq)
-	if isChunk {
-		finishSpan(ctx, httpUploadChunkError(resp, err))
-	} else if resp != nil {
-		recordUploadIDFromHeader(ctx, resp.Header)
-	}
-	recordHTTPWritePayload(req, resp)
 	return resp, err
 }
 
@@ -477,10 +462,6 @@ func (c *httpStorageClient) ListObjects(ctx context.Co
 		var err error
 		ctx, record := startMetricsOp(it.ctx, "ListObjects", true)
 		defer func() { record(err) }()
-		// Add trace span around List API call within the fetch.
-		// Bucket.Objects has no operation span, so gcp.storage.uri is recorded on each per-page ObjectsListCall span.
-		ctx, _ = startSpan(ctx, "httpStorageClient.ObjectsListCall", withStorageURI(bucket, ""), rpcSystemHTTPOpt)
-		defer func() { endSpan(ctx, err) }()
 		req := c.raw.Objects.List(bucket)
 		if it.query.SoftDeleted {
 			req.SoftDeleted(it.query.SoftDeleted)
@@ -1002,9 +983,6 @@ func (c *httpStorageClient) NewRangeReader(ctx context
 }
 
 func (c *httpStorageClient) NewRangeReader(ctx context.Context, params *newRangeReaderParams, opts ...storageOption) (r *Reader, err error) {
-	ctx, _ = startSpan(ctx, "httpStorageClient.NewRangeReader", rpcSystemHTTPOpt)
-	defer func() { endSpan(ctx, err) }()
-
 	s := callSettings(c.settings, opts...)
 
 	if c.config.useJSONforReads {
@@ -1194,12 +1172,10 @@ func (c *httpStorageClient) OpenWriter(params *openWri
 		if attrs.MD5 != nil {
 			rawObj.Md5Hash = base64.StdEncoding.EncodeToString(attrs.MD5)
 		}
-		// Attach the aligned chunk size so trackingTransport can record Storage.UploadChunk spans.
-		uploadCtx := withUploadChunkSize(params.ctx, params.chunkSize)
 		call := c.raw.Objects.Insert(params.bucket, rawObj).
 			Media(pr, mediaOpts...).
 			Projection("full").
-			Context(uploadCtx).
+			Context(params.ctx).
 			Name(params.attrs.Name)
 		call.ProgressUpdater(func(n, _ int64) { progress(n) })
 
@@ -1611,7 +1587,6 @@ func readerReopen(ctx context.Context, header http.Hea
 		var res *http.Response
 		err = run(ctx, func(ctx context.Context) error {
 			res, err = doDownload(ctx)
-			recordHTTPReadPayload(ctx, res, start, params.length)
 			if err != nil {
 				return formatObjectErr(err)
 			}
