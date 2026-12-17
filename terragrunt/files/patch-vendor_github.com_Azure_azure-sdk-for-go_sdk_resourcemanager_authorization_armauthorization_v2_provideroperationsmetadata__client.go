--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/provideroperationsmetadata_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/provideroperationsmetadata_client.go
@@ -49,8 +49,6 @@ func (client *ProviderOperationsMetadataClient) Get(ct
 	var err error
 	const operationName = "ProviderOperationsMetadataClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProviderOperationsMetadataClientGetResponse{}, err
