--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignmentschedules_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/roleassignmentschedules_client.go
@@ -52,8 +52,6 @@ func (client *RoleAssignmentSchedulesClient) Get(ctx c
 	var err error
 	const operationName = "RoleAssignmentSchedulesClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleAssignmentScheduleName, options)
 	if err != nil {
 		return RoleAssignmentSchedulesClientGetResponse{}, err
