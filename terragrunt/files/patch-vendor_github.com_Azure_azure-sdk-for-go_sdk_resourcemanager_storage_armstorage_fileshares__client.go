--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/fileshares_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/fileshares_client.go
@@ -58,8 +58,6 @@ func (client *FileSharesClient) Create(ctx context.Con
 	var err error
 	const operationName = "FileSharesClient.Create"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createCreateRequest(ctx, resourceGroupName, accountName, shareName, fileShare, options)
 	if err != nil {
 		return FileSharesClientCreateResponse{}, err
@@ -136,8 +134,6 @@ func (client *FileSharesClient) Delete(ctx context.Con
 	var err error
 	const operationName = "FileSharesClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, accountName, shareName, options)
 	if err != nil {
 		return FileSharesClientDeleteResponse{}, err
@@ -204,8 +200,6 @@ func (client *FileSharesClient) Get(ctx context.Contex
 	var err error
 	const operationName = "FileSharesClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, accountName, shareName, options)
 	if err != nil {
 		return FileSharesClientGetResponse{}, err
@@ -283,8 +277,6 @@ func (client *FileSharesClient) Lease(ctx context.Cont
 	var err error
 	const operationName = "FileSharesClient.Lease"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.leaseCreateRequest(ctx, resourceGroupName, accountName, shareName, options)
 	if err != nil {
 		return FileSharesClientLeaseResponse{}, err
@@ -441,8 +433,6 @@ func (client *FileSharesClient) Restore(ctx context.Co
 	var err error
 	const operationName = "FileSharesClient.Restore"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.restoreCreateRequest(ctx, resourceGroupName, accountName, shareName, deletedShare, options)
 	if err != nil {
 		return FileSharesClientRestoreResponse{}, err
@@ -508,8 +498,6 @@ func (client *FileSharesClient) Update(ctx context.Con
 	var err error
 	const operationName = "FileSharesClient.Update"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateCreateRequest(ctx, resourceGroupName, accountName, shareName, fileShare, options)
 	if err != nil {
 		return FileSharesClientUpdateResponse{}, err
