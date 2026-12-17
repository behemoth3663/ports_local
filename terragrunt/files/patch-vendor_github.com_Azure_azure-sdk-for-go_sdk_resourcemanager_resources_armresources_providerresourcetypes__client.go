--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/providerresourcetypes_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/providerresourcetypes_client.go
@@ -54,8 +54,6 @@ func (client *ProviderResourceTypesClient) List(ctx co
 	var err error
 	const operationName = "ProviderResourceTypesClient.List"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProviderResourceTypesClientListResponse{}, err
