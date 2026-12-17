--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/tags_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/tags_client.go
@@ -55,8 +55,6 @@ func (client *TagsClient) CreateOrUpdate(ctx context.C
 	var err error
 	const operationName = "TagsClient.CreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, tagName, options)
 	if err != nil {
 		return TagsClientCreateOrUpdateResponse{}, err
@@ -116,8 +114,6 @@ func (client *TagsClient) CreateOrUpdateAtScope(ctx co
 	var err error
 	const operationName = "TagsClient.CreateOrUpdateAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateAtScopeCreateRequest(ctx, scope, parameters, options)
 	if err != nil {
 		return TagsClientCreateOrUpdateAtScopeResponse{}, err
@@ -174,8 +170,6 @@ func (client *TagsClient) CreateOrUpdateValue(ctx cont
 	var err error
 	const operationName = "TagsClient.CreateOrUpdateValue"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateValueCreateRequest(ctx, tagName, tagValue, options)
 	if err != nil {
 		return TagsClientCreateOrUpdateValueResponse{}, err
@@ -239,8 +233,6 @@ func (client *TagsClient) Delete(ctx context.Context, 
 	var err error
 	const operationName = "TagsClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, tagName, options)
 	if err != nil {
 		return TagsClientDeleteResponse{}, err
@@ -288,8 +280,6 @@ func (client *TagsClient) DeleteAtScope(ctx context.Co
 	var err error
 	const operationName = "TagsClient.DeleteAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteAtScopeCreateRequest(ctx, scope, options)
 	if err != nil {
 		return TagsClientDeleteAtScopeResponse{}, err
@@ -333,8 +323,6 @@ func (client *TagsClient) DeleteValue(ctx context.Cont
 	var err error
 	const operationName = "TagsClient.DeleteValue"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteValueCreateRequest(ctx, tagName, tagValue, options)
 	if err != nil {
 		return TagsClientDeleteValueResponse{}, err
@@ -386,8 +374,6 @@ func (client *TagsClient) GetAtScope(ctx context.Conte
 	var err error
 	const operationName = "TagsClient.GetAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtScopeCreateRequest(ctx, scope, options)
 	if err != nil {
 		return TagsClientGetAtScopeResponse{}, err
@@ -498,8 +484,6 @@ func (client *TagsClient) UpdateAtScope(ctx context.Co
 	var err error
 	const operationName = "TagsClient.UpdateAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateAtScopeCreateRequest(ctx, scope, parameters, options)
 	if err != nil {
 		return TagsClientUpdateAtScopeResponse{}, err
