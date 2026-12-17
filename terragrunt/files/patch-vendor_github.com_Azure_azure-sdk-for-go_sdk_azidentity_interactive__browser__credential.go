--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/interactive_browser_credential.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/interactive_browser_credential.go
@@ -8,7 +8,6 @@ import (
 
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
-	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
 )
 
 const credNameBrowser = "InteractiveBrowserCredential"
@@ -104,8 +103,6 @@ func (c *InteractiveBrowserCredential) Authenticate(ct
 // GetToken calls will automatically use the returned AuthenticationRecord.
 func (c *InteractiveBrowserCredential) Authenticate(ctx context.Context, opts *policy.TokenRequestOptions) (AuthenticationRecord, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameBrowser+"."+traceOpAuthenticate, c.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := c.client.Authenticate(ctx, opts)
 	return tk, err
 }
@@ -113,8 +110,6 @@ func (c *InteractiveBrowserCredential) GetToken(ctx co
 // GetToken requests an access token from Microsoft Entra ID. This method is called automatically by Azure SDK clients.
 func (c *InteractiveBrowserCredential) GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameBrowser+"."+traceOpGetToken, c.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := c.client.GetToken(ctx, opts)
 	return tk, err
 }
