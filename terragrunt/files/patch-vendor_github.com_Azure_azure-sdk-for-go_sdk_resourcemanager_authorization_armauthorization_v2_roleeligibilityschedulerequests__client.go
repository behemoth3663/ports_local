--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleeligibilityschedulerequests_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleeligibilityschedulerequests_client.go
@@ -52,8 +52,6 @@ func (client *RoleEligibilityScheduleRequestsClient) C
 	var err error
 	const operationName = "RoleEligibilityScheduleRequestsClient.Cancel"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelCreateRequest(ctx, scope, roleEligibilityScheduleRequestName, options)
 	if err != nil {
 		return RoleEligibilityScheduleRequestsClientCancelResponse{}, err
@@ -105,8 +103,6 @@ func (client *RoleEligibilityScheduleRequestsClient) C
 	var err error
 	const operationName = "RoleEligibilityScheduleRequestsClient.Create"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createCreateRequest(ctx, scope, roleEligibilityScheduleRequestName, parameters, options)
 	if err != nil {
 		return RoleEligibilityScheduleRequestsClientCreateResponse{}, err
@@ -166,8 +162,6 @@ func (client *RoleEligibilityScheduleRequestsClient) G
 	var err error
 	const operationName = "RoleEligibilityScheduleRequestsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleEligibilityScheduleRequestName, options)
 	if err != nil {
 		return RoleEligibilityScheduleRequestsClientGetResponse{}, err
@@ -281,8 +275,6 @@ func (client *RoleEligibilityScheduleRequestsClient) V
 	var err error
 	const operationName = "RoleEligibilityScheduleRequestsClient.Validate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateCreateRequest(ctx, scope, roleEligibilityScheduleRequestName, parameters, options)
 	if err != nil {
 		return RoleEligibilityScheduleRequestsClientValidateResponse{}, err
