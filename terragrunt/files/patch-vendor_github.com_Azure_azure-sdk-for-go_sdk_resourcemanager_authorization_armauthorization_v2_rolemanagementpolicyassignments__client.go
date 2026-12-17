--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/rolemanagementpolicyassignments_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/rolemanagementpolicyassignments_client.go
@@ -53,8 +53,6 @@ func (client *RoleManagementPolicyAssignmentsClient) C
 	var err error
 	const operationName = "RoleManagementPolicyAssignmentsClient.Create"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createCreateRequest(ctx, scope, roleManagementPolicyAssignmentName, parameters, options)
 	if err != nil {
 		return RoleManagementPolicyAssignmentsClientCreateResponse{}, err
@@ -114,8 +112,6 @@ func (client *RoleManagementPolicyAssignmentsClient) D
 	var err error
 	const operationName = "RoleManagementPolicyAssignmentsClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, scope, roleManagementPolicyAssignmentName, options)
 	if err != nil {
 		return RoleManagementPolicyAssignmentsClientDeleteResponse{}, err
@@ -162,8 +158,6 @@ func (client *RoleManagementPolicyAssignmentsClient) G
 	var err error
 	const operationName = "RoleManagementPolicyAssignmentsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleManagementPolicyAssignmentName, options)
 	if err != nil {
 		return RoleManagementPolicyAssignmentsClientGetResponse{}, err
