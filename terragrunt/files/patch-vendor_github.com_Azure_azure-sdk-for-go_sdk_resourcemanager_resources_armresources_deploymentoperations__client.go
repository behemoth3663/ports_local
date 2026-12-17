--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/deploymentoperations_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/deploymentoperations_client.go
@@ -57,8 +57,6 @@ func (client *DeploymentOperationsClient) Get(ctx cont
 	var err error
 	const operationName = "DeploymentOperationsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, deploymentName, operationID, options)
 	if err != nil {
 		return DeploymentOperationsClientGetResponse{}, err
@@ -127,8 +125,6 @@ func (client *DeploymentOperationsClient) GetAtManagem
 	var err error
 	const operationName = "DeploymentOperationsClient.GetAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, operationID, options)
 	if err != nil {
 		return DeploymentOperationsClientGetAtManagementGroupScopeResponse{}, err
@@ -193,8 +189,6 @@ func (client *DeploymentOperationsClient) GetAtScope(c
 	var err error
 	const operationName = "DeploymentOperationsClient.GetAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtScopeCreateRequest(ctx, scope, deploymentName, operationID, options)
 	if err != nil {
 		return DeploymentOperationsClientGetAtScopeResponse{}, err
@@ -255,8 +249,6 @@ func (client *DeploymentOperationsClient) GetAtSubscri
 	var err error
 	const operationName = "DeploymentOperationsClient.GetAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtSubscriptionScopeCreateRequest(ctx, deploymentName, operationID, options)
 	if err != nil {
 		return DeploymentOperationsClientGetAtSubscriptionScopeResponse{}, err
@@ -320,8 +312,6 @@ func (client *DeploymentOperationsClient) GetAtTenantS
 	var err error
 	const operationName = "DeploymentOperationsClient.GetAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtTenantScopeCreateRequest(ctx, deploymentName, operationID, options)
 	if err != nil {
 		return DeploymentOperationsClientGetAtTenantScopeResponse{}, err
