--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/fileservices_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/fileservices_client.go
@@ -55,8 +55,6 @@ func (client *FileServicesClient) GetServiceProperties
 	var err error
 	const operationName = "FileServicesClient.GetServiceProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getServicePropertiesCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return FileServicesClientGetServicePropertiesResponse{}, err
@@ -123,8 +121,6 @@ func (client *FileServicesClient) GetServiceUsage(ctx 
 	var err error
 	const operationName = "FileServicesClient.GetServiceUsage"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getServiceUsageCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return FileServicesClientGetServiceUsageResponse{}, err
@@ -190,8 +186,6 @@ func (client *FileServicesClient) List(ctx context.Con
 	var err error
 	const operationName = "FileServicesClient.List"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return FileServicesClientListResponse{}, err
@@ -328,8 +322,6 @@ func (client *FileServicesClient) SetServiceProperties
 	var err error
 	const operationName = "FileServicesClient.SetServiceProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.setServicePropertiesCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return FileServicesClientSetServicePropertiesResponse{}, err
