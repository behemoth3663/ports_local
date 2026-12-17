--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/client.go
@@ -58,8 +58,6 @@ func (client *Client) CheckExistence(ctx context.Conte
 	var err error
 	const operationName = "Client.CheckExistence"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceCreateRequest(ctx, resourceGroupName, resourceProviderNamespace, parentResourcePath, resourceType, resourceName, apiVersion, options)
 	if err != nil {
 		return ClientCheckExistenceResponse{}, err
@@ -118,8 +116,6 @@ func (client *Client) CheckExistenceByID(ctx context.C
 	var err error
 	const operationName = "Client.CheckExistenceByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceByIDCreateRequest(ctx, resourceID, apiVersion, options)
 	if err != nil {
 		return ClientCheckExistenceByIDResponse{}, err
@@ -187,8 +183,6 @@ func (client *Client) createOrUpdate(ctx context.Conte
 	var err error
 	const operationName = "Client.BeginCreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, resourceGroupName, resourceProviderNamespace, parentResourcePath, resourceType, resourceName, apiVersion, parameters, options)
 	if err != nil {
 		return nil, err
@@ -274,8 +268,6 @@ func (client *Client) createOrUpdateByID(ctx context.C
 	var err error
 	const operationName = "Client.BeginCreateOrUpdateByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateByIDCreateRequest(ctx, resourceID, apiVersion, parameters, options)
 	if err != nil {
 		return nil, err
@@ -345,8 +337,6 @@ func (client *Client) deleteOperation(ctx context.Cont
 	var err error
 	const operationName = "Client.BeginDelete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, resourceProviderNamespace, parentResourcePath, resourceType, resourceName, apiVersion, options)
 	if err != nil {
 		return nil, err
@@ -427,8 +417,6 @@ func (client *Client) deleteByID(ctx context.Context, 
 	var err error
 	const operationName = "Client.BeginDeleteByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteByIDCreateRequest(ctx, resourceID, apiVersion, options)
 	if err != nil {
 		return nil, err
@@ -474,8 +462,6 @@ func (client *Client) Get(ctx context.Context, resourc
 	var err error
 	const operationName = "Client.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, resourceProviderNamespace, parentResourcePath, resourceType, resourceName, apiVersion, options)
 	if err != nil {
 		return ClientGetResponse{}, err
@@ -545,8 +531,6 @@ func (client *Client) GetByID(ctx context.Context, res
 	var err error
 	const operationName = "Client.GetByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getByIDCreateRequest(ctx, resourceID, apiVersion, options)
 	if err != nil {
 		return ClientGetByIDResponse{}, err
@@ -757,8 +741,6 @@ func (client *Client) moveResources(ctx context.Contex
 	var err error
 	const operationName = "Client.BeginMoveResources"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.moveResourcesCreateRequest(ctx, sourceResourceGroupName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -836,8 +818,6 @@ func (client *Client) update(ctx context.Context, reso
 	var err error
 	const operationName = "Client.BeginUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateCreateRequest(ctx, resourceGroupName, resourceProviderNamespace, parentResourcePath, resourceType, resourceName, apiVersion, parameters, options)
 	if err != nil {
 		return nil, err
@@ -922,8 +902,6 @@ func (client *Client) updateByID(ctx context.Context, 
 	var err error
 	const operationName = "Client.BeginUpdateByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateByIDCreateRequest(ctx, resourceID, apiVersion, parameters, options)
 	if err != nil {
 		return nil, err
@@ -999,8 +977,6 @@ func (client *Client) validateMoveResources(ctx contex
 	var err error
 	const operationName = "Client.BeginValidateMoveResources"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateMoveResourcesCreateRequest(ctx, sourceResourceGroupName, parameters, options)
 	if err != nil {
 		return nil, err
