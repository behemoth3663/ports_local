--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignmentscheduleinstances_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignmentscheduleinstances_client.go
@@ -52,8 +52,6 @@ func (client *RoleAssignmentScheduleInstancesClient) G
 	var err error
 	const operationName = "RoleAssignmentScheduleInstancesClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleAssignmentScheduleInstanceName, options)
 	if err != nil {
 		return RoleAssignmentScheduleInstancesClientGetResponse{}, err
