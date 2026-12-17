--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/globaladministrator_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/globaladministrator_client.go
@@ -47,8 +47,6 @@ func (client *GlobalAdministratorClient) ElevateAccess
 	var err error
 	const operationName = "GlobalAdministratorClient.ElevateAccess"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.elevateAccessCreateRequest(ctx, options)
 	if err != nil {
 		return GlobalAdministratorClientElevateAccessResponse{}, err
