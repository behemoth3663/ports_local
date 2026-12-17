--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/tableservices_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/tableservices_client.go
@@ -54,8 +54,6 @@ func (client *TableServicesClient) GetServicePropertie
 	var err error
 	const operationName = "TableServicesClient.GetServiceProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getServicePropertiesCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return TableServicesClientGetServicePropertiesResponse{}, err
@@ -120,8 +118,6 @@ func (client *TableServicesClient) List(ctx context.Co
 	var err error
 	const operationName = "TableServicesClient.List"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return TableServicesClientListResponse{}, err
@@ -189,8 +185,6 @@ func (client *TableServicesClient) SetServicePropertie
 	var err error
 	const operationName = "TableServicesClient.SetServiceProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.setServicePropertiesCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return TableServicesClientSetServicePropertiesResponse{}, err
