--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/denyassignments_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/denyassignments_client.go
@@ -54,8 +54,6 @@ func (client *DenyAssignmentsClient) Get(ctx context.C
 	var err error
 	const operationName = "DenyAssignmentsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, denyAssignmentID, options)
 	if err != nil {
 		return DenyAssignmentsClientGetResponse{}, err
@@ -112,8 +110,6 @@ func (client *DenyAssignmentsClient) GetByID(ctx conte
 	var err error
 	const operationName = "DenyAssignmentsClient.GetByID"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getByIDCreateRequest(ctx, denyAssignmentID, options)
 	if err != nil {
 		return DenyAssignmentsClientGetByIDResponse{}, err
