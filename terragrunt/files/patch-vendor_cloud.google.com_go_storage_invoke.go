--- vendor/cloud.google.com/go/storage/invoke.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/cloud.google.com/go/storage/invoke.go
@@ -131,7 +131,7 @@ func run(ctx context.Context, call func(ctx context.Co
 	}
 	if (retry.policy == RetryIdempotent && !isIdempotent) || retry.policy == RetryNever {
 		ctxWithHeaders := setInvocationHeaders(ctx, invocationID, attempts)
-		return call(withRetryAttempt(ctxWithHeaders, attempts))
+		return call(ctxWithHeaders)
 	}
 	initialBo := gax.Backoff{}
 	if retry.backoff != nil {
@@ -161,7 +161,7 @@ func run(ctx context.Context, call func(ctx context.Co
 		}
 
 		ctxWithHeaders := setInvocationHeaders(ctx, invocationID, attempts)
-		lastErr = call(withRetryAttempt(ctxWithHeaders, attempts))
+		lastErr = call(ctxWithHeaders)
 		if lastErr == nil {
 			return nil
 		}
@@ -187,11 +187,7 @@ func run(ctx context.Context, call func(ctx context.Co
 		}
 
 		attempts++
-		backoffStart := time.Now()
 		ctxErr := gax.Sleep(ctx, bo.Pause())
-		// The backoff is recorded even if ctx ended during the sleep so that the
-		// trace shows the time spent waiting before giving up.
-		recordRetryBackoff(ctx, backoffStart)
 		if ctxErr != nil {
 			return wrappedCallErr{ctxErr: ctxErr, wrappedErr: lastErr}
 		}
