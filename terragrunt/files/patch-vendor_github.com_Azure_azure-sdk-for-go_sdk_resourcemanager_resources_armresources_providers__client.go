--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/providers_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/providers_client.go
@@ -53,8 +53,6 @@ func (client *ProvidersClient) Get(ctx context.Context
 	var err error
 	const operationName = "ProvidersClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProvidersClientGetResponse{}, err
@@ -116,8 +114,6 @@ func (client *ProvidersClient) GetAtTenantScope(ctx co
 	var err error
 	const operationName = "ProvidersClient.GetAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtTenantScopeCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProvidersClientGetAtTenantScopeResponse{}, err
@@ -286,8 +282,6 @@ func (client *ProvidersClient) ProviderPermissions(ctx
 	var err error
 	const operationName = "ProvidersClient.ProviderPermissions"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.providerPermissionsCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProvidersClientProviderPermissionsResponse{}, err
@@ -345,8 +339,6 @@ func (client *ProvidersClient) Register(ctx context.Co
 	var err error
 	const operationName = "ProvidersClient.Register"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.registerCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProvidersClientRegisterResponse{}, err
@@ -412,8 +404,6 @@ func (client *ProvidersClient) RegisterAtManagementGro
 	var err error
 	const operationName = "ProvidersClient.RegisterAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.registerAtManagementGroupScopeCreateRequest(ctx, resourceProviderNamespace, groupID, options)
 	if err != nil {
 		return ProvidersClientRegisterAtManagementGroupScopeResponse{}, err
@@ -461,8 +451,6 @@ func (client *ProvidersClient) Unregister(ctx context.
 	var err error
 	const operationName = "ProvidersClient.Unregister"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.unregisterCreateRequest(ctx, resourceProviderNamespace, options)
 	if err != nil {
 		return ProvidersClientUnregisterResponse{}, err
