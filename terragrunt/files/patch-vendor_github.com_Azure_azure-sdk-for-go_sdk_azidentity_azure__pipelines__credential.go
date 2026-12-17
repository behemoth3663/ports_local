--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/azure_pipelines_credential.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/azure_pipelines_credential.go
@@ -108,8 +108,6 @@ func (a *AzurePipelinesCredential) GetToken(ctx contex
 // GetToken requests an access token from Microsoft Entra ID. Azure SDK clients call this method automatically.
 func (a *AzurePipelinesCredential) GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameAzurePipelines+"."+traceOpGetToken, a.cred.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := a.cred.GetToken(ctx, opts)
 	return tk, err
 }
