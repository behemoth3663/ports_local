--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/device_code_credential.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azidentity/device_code_credential.go
@@ -9,7 +9,6 @@ import (
 
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
-	"github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime"
 )
 
 const credNameDeviceCode = "DeviceCodeCredential"
@@ -123,8 +122,6 @@ func (c *DeviceCodeCredential) Authenticate(ctx contex
 // GetToken calls will automatically use the returned AuthenticationRecord.
 func (c *DeviceCodeCredential) Authenticate(ctx context.Context, opts *policy.TokenRequestOptions) (AuthenticationRecord, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameDeviceCode+"."+traceOpAuthenticate, c.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := c.client.Authenticate(ctx, opts)
 	return tk, err
 }
@@ -133,8 +130,6 @@ func (c *DeviceCodeCredential) GetToken(ctx context.Co
 // This method is called automatically by Azure SDK clients.
 func (c *DeviceCodeCredential) GetToken(ctx context.Context, opts policy.TokenRequestOptions) (azcore.AccessToken, error) {
 	var err error
-	ctx, endSpan := runtime.StartSpan(ctx, credNameDeviceCode+"."+traceOpGetToken, c.client.azClient.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	tk, err := c.client.GetToken(ctx, opts)
 	return tk, err
 }
