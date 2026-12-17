--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/pipeline.go.orig	2026-12-17 20:18:53 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/pipeline.go
@@ -86,7 +86,6 @@ func NewPipeline(module, version string, plOpts Pipeli
 	policies = append(policies, plOpts.PerRetry...)
 	policies = append(policies, cp.PerRetryPolicies...)
 	policies = append(policies, exported.PolicyFunc(httpHeaderPolicy))
-	policies = append(policies, newHTTPTracePolicy(sanitizer))
 	policies = append(policies, newLogPolicy(&cp.Logging, sanitizer))
 	policies = append(policies, exported.PolicyFunc(bodyDownloadPolicy))
 	transport := cp.Transport
