--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/username_password_credential.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/username_password_credential.go
@@ -8,7 +8,6 @@ import (
 
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
-	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
 )
 
 const credNameUserPassword = "UsernamePasswordCredential"
@@ -81,8 +80,6 @@ func (c *UsernamePasswordCredential) Authenticate(ctx 
 // Authenticate the user. Subsequent calls to GetToken will automatically use the returned AuthenticationRecord.
 func (c *UsernamePasswordCredential) Authenticate(ctx context.Context, opts *policy.TokenRequestOptions) (AuthenticationRecord, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameUserPassword+"."+traceOpAuthenticate, c.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := c.client.Authenticate(ctx, opts)
 	return tk, err
 }
@@ -90,8 +87,6 @@ func (c *UsernamePasswordCredential) GetToken(ctx cont
 // GetToken requests an access token from Microsoft Entra ID. This method is called automatically by Azure SDK clients.
 func (c *UsernamePasswordCredential) GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameUserPassword+"."+traceOpGetToken, c.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := c.client.GetToken(ctx, opts)
 	return tk, err
 }
