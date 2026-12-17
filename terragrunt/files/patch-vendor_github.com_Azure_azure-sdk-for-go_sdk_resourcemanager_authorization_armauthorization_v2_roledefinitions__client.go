--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roledefinitions_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roledefinitions_client.go
@@ -53,8 +53,6 @@ func (client *RoleDefinitionsClient) CreateOrUpdate(ct
 	var err error
 	const operationName = "RoleDefinitionsClient.CreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, scope, roleDefinitionID, roleDefinition, options)
 	if err != nil {
 		return RoleDefinitionsClientCreateOrUpdateResponse{}, err
@@ -113,8 +111,6 @@ func (client *RoleDefinitionsClient) Delete(ctx contex
 	var err error
 	const operationName = "RoleDefinitionsClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, scope, roleDefinitionID, options)
 	if err != nil {
 		return RoleDefinitionsClientDeleteResponse{}, err
@@ -170,8 +166,6 @@ func (client *RoleDefinitionsClient) Get(ctx context.C
 	var err error
 	const operationName = "RoleDefinitionsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleDefinitionID, options)
 	if err != nil {
 		return RoleDefinitionsClientGetResponse{}, err
@@ -228,8 +222,6 @@ func (client *RoleDefinitionsClient) GetByID(ctx conte
 	var err error
 	const operationName = "RoleDefinitionsClient.GetByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getByIDCreateRequest(ctx, roleID, options)
 	if err != nil {
 		return RoleDefinitionsClientGetByIDResponse{}, err
