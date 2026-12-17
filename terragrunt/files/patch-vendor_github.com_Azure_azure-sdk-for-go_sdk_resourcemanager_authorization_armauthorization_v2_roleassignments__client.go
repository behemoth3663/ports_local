--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignments_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignments_client.go
@@ -58,8 +58,6 @@ func (client *RoleAssignmentsClient) Create(ctx contex
 	var err error
 	const operationName = "RoleAssignmentsClient.Create"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createCreateRequest(ctx, scope, roleAssignmentName, parameters, options)
 	if err != nil {
 		return RoleAssignmentsClientCreateResponse{}, err
@@ -118,8 +116,6 @@ func (client *RoleAssignmentsClient) CreateByID(ctx co
 	var err error
 	const operationName = "RoleAssignmentsClient.CreateByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createByIDCreateRequest(ctx, roleAssignmentID, parameters, options)
 	if err != nil {
 		return RoleAssignmentsClientCreateByIDResponse{}, err
@@ -177,8 +173,6 @@ func (client *RoleAssignmentsClient) Delete(ctx contex
 	var err error
 	const operationName = "RoleAssignmentsClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, scope, roleAssignmentName, options)
 	if err != nil {
 		return RoleAssignmentsClientDeleteResponse{}, err
@@ -236,8 +230,6 @@ func (client *RoleAssignmentsClient) DeleteByID(ctx co
 	var err error
 	const operationName = "RoleAssignmentsClient.DeleteByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteByIDCreateRequest(ctx, roleAssignmentID, options)
 	if err != nil {
 		return RoleAssignmentsClientDeleteByIDResponse{}, err
@@ -295,8 +287,6 @@ func (client *RoleAssignmentsClient) Get(ctx context.C
 	var err error
 	const operationName = "RoleAssignmentsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleAssignmentName, options)
 	if err != nil {
 		return RoleAssignmentsClientGetResponse{}, err
@@ -353,8 +343,6 @@ func (client *RoleAssignmentsClient) GetByID(ctx conte
 	var err error
 	const operationName = "RoleAssignmentsClient.GetByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getByIDCreateRequest(ctx, roleAssignmentID, options)
 	if err != nil {
 		return RoleAssignmentsClientGetByIDResponse{}, err
