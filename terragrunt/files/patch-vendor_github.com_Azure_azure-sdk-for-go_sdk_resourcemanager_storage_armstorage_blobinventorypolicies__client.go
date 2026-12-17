--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/blobinventorypolicies_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/blobinventorypolicies_client.go
@@ -55,8 +55,6 @@ func (client *BlobInventoryPoliciesClient) CreateOrUpd
 	var err error
 	const operationName = "BlobInventoryPoliciesClient.CreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, resourceGroupName, accountName, blobInventoryPolicyName, properties, options)
 	if err != nil {
 		return BlobInventoryPoliciesClientCreateOrUpdateResponse{}, err
@@ -129,8 +127,6 @@ func (client *BlobInventoryPoliciesClient) Delete(ctx 
 	var err error
 	const operationName = "BlobInventoryPoliciesClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, accountName, blobInventoryPolicyName, options)
 	if err != nil {
 		return BlobInventoryPoliciesClientDeleteResponse{}, err
@@ -190,8 +186,6 @@ func (client *BlobInventoryPoliciesClient) Get(ctx con
 	var err error
 	const operationName = "BlobInventoryPoliciesClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, accountName, blobInventoryPolicyName, options)
 	if err != nil {
 		return BlobInventoryPoliciesClientGetResponse{}, err
