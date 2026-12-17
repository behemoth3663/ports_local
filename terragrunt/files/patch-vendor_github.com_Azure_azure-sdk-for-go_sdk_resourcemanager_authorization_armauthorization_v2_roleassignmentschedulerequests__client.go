--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignmentschedulerequests_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignmentschedulerequests_client.go
@@ -52,8 +52,6 @@ func (client *RoleAssignmentScheduleRequestsClient) Ca
 	var err error
 	const operationName = "RoleAssignmentScheduleRequestsClient.Cancel"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelCreateRequest(ctx, scope, roleAssignmentScheduleRequestName, options)
 	if err != nil {
 		return RoleAssignmentScheduleRequestsClientCancelResponse{}, err
@@ -106,8 +104,6 @@ func (client *RoleAssignmentScheduleRequestsClient) Cr
 	var err error
 	const operationName = "RoleAssignmentScheduleRequestsClient.Create"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createCreateRequest(ctx, scope, roleAssignmentScheduleRequestName, parameters, options)
 	if err != nil {
 		return RoleAssignmentScheduleRequestsClientCreateResponse{}, err
@@ -167,8 +163,6 @@ func (client *RoleAssignmentScheduleRequestsClient) Ge
 	var err error
 	const operationName = "RoleAssignmentScheduleRequestsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleAssignmentScheduleRequestName, options)
 	if err != nil {
 		return RoleAssignmentScheduleRequestsClientGetResponse{}, err
@@ -282,8 +276,6 @@ func (client *RoleAssignmentScheduleRequestsClient) Va
 	var err error
 	const operationName = "RoleAssignmentScheduleRequestsClient.Validate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateCreateRequest(ctx, scope, roleAssignmentScheduleRequestName, parameters, options)
 	if err != nil {
 		return RoleAssignmentScheduleRequestsClientValidateResponse{}, err
