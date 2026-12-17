--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/rolemanagementpolicies_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/authorization/armauthorization/v2/rolemanagementpolicies_client.go
@@ -52,8 +52,6 @@ func (client *RoleManagementPoliciesClient) Delete(ctx
 	var err error
 	const operationName = "RoleManagementPoliciesClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, scope, roleManagementPolicyName, options)
 	if err != nil {
 		return RoleManagementPoliciesClientDeleteResponse{}, err
@@ -100,8 +98,6 @@ func (client *RoleManagementPoliciesClient) Get(ctx co
 	var err error
 	const operationName = "RoleManagementPoliciesClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, scope, roleManagementPolicyName, options)
 	if err != nil {
 		return RoleManagementPoliciesClientGetResponse{}, err
@@ -212,8 +208,6 @@ func (client *RoleManagementPoliciesClient) Update(ctx
 	var err error
 	const operationName = "RoleManagementPoliciesClient.Update"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateCreateRequest(ctx, scope, roleManagementPolicyName, parameters, options)
 	if err != nil {
 		return RoleManagementPoliciesClientUpdateResponse{}, err
