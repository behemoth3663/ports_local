--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/localusers_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/localusers_client.go
@@ -58,8 +58,6 @@ func (client *LocalUsersClient) CreateOrUpdate(ctx con
 	var err error
 	const operationName = "LocalUsersClient.CreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, resourceGroupName, accountName, username, properties, options)
 	if err != nil {
 		return LocalUsersClientCreateOrUpdateResponse{}, err
@@ -132,8 +130,6 @@ func (client *LocalUsersClient) Delete(ctx context.Con
 	var err error
 	const operationName = "LocalUsersClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, accountName, username, options)
 	if err != nil {
 		return LocalUsersClientDeleteResponse{}, err
@@ -193,8 +189,6 @@ func (client *LocalUsersClient) Get(ctx context.Contex
 	var err error
 	const operationName = "LocalUsersClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, accountName, username, options)
 	if err != nil {
 		return LocalUsersClientGetResponse{}, err
@@ -339,8 +333,6 @@ func (client *LocalUsersClient) ListKeys(ctx context.C
 	var err error
 	const operationName = "LocalUsersClient.ListKeys"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listKeysCreateRequest(ctx, resourceGroupName, accountName, username, options)
 	if err != nil {
 		return LocalUsersClientListKeysResponse{}, err
@@ -411,8 +403,6 @@ func (client *LocalUsersClient) RegeneratePassword(ctx
 	var err error
 	const operationName = "LocalUsersClient.RegeneratePassword"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.regeneratePasswordCreateRequest(ctx, resourceGroupName, accountName, username, options)
 	if err != nil {
 		return LocalUsersClientRegeneratePasswordResponse{}, err
