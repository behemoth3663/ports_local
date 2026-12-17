--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/queueservices_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/queueservices_client.go
@@ -54,8 +54,6 @@ func (client *QueueServicesClient) GetServicePropertie
 	var err error
 	const operationName = "QueueServicesClient.GetServiceProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getServicePropertiesCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return QueueServicesClientGetServicePropertiesResponse{}, err
@@ -120,8 +118,6 @@ func (client *QueueServicesClient) List(ctx context.Co
 	var err error
 	const operationName = "QueueServicesClient.List"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return QueueServicesClientListResponse{}, err
@@ -189,8 +185,6 @@ func (client *QueueServicesClient) SetServicePropertie
 	var err error
 	const operationName = "QueueServicesClient.SetServiceProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.setServicePropertiesCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return QueueServicesClientSetServicePropertiesResponse{}, err
