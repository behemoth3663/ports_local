--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/resourcegroups_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/resourcegroups_client.go
@@ -54,8 +54,6 @@ func (client *ResourceGroupsClient) CheckExistence(ctx
 	var err error
 	const operationName = "ResourceGroupsClient.CheckExistence"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceCreateRequest(ctx, resourceGroupName, options)
 	if err != nil {
 		return ResourceGroupsClientCheckExistenceResponse{}, err
@@ -106,8 +104,6 @@ func (client *ResourceGroupsClient) CreateOrUpdate(ctx
 	var err error
 	const operationName = "ResourceGroupsClient.CreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, resourceGroupName, parameters, options)
 	if err != nil {
 		return ResourceGroupsClientCreateOrUpdateResponse{}, err
@@ -192,8 +188,6 @@ func (client *ResourceGroupsClient) deleteOperation(ct
 	var err error
 	const operationName = "ResourceGroupsClient.BeginDelete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, options)
 	if err != nil {
 		return nil, err
@@ -268,8 +262,6 @@ func (client *ResourceGroupsClient) exportTemplate(ctx
 	var err error
 	const operationName = "ResourceGroupsClient.BeginExportTemplate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.exportTemplateCreateRequest(ctx, resourceGroupName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -320,8 +312,6 @@ func (client *ResourceGroupsClient) Get(ctx context.Co
 	var err error
 	const operationName = "ResourceGroupsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, options)
 	if err != nil {
 		return ResourceGroupsClientGetResponse{}, err
@@ -442,8 +432,6 @@ func (client *ResourceGroupsClient) Update(ctx context
 	var err error
 	const operationName = "ResourceGroupsClient.Update"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateCreateRequest(ctx, resourceGroupName, parameters, options)
 	if err != nil {
 		return ResourceGroupsClientUpdateResponse{}, err
