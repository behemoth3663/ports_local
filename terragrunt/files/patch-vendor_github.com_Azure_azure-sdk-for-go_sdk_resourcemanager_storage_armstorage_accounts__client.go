--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/accounts_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/storage/armstorage/accounts_client.go
@@ -75,8 +75,6 @@ func (client *AccountsClient) abortHierarchicalNamespa
 	var err error
 	const operationName = "AccountsClient.BeginAbortHierarchicalNamespaceMigration"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.abortHierarchicalNamespaceMigrationCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return nil, err
@@ -130,8 +128,6 @@ func (client *AccountsClient) CheckNameAvailability(ct
 	var err error
 	const operationName = "AccountsClient.CheckNameAvailability"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkNameAvailabilityCreateRequest(ctx, accountName, options)
 	if err != nil {
 		return AccountsClientCheckNameAvailabilityResponse{}, err
@@ -218,8 +214,6 @@ func (client *AccountsClient) create(ctx context.Conte
 	var err error
 	const operationName = "AccountsClient.BeginCreate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -306,8 +300,6 @@ func (client *AccountsClient) customerInitiatedMigrati
 	var err error
 	const operationName = "AccountsClient.BeginCustomerInitiatedMigration"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.customerInitiatedMigrationCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -364,8 +356,6 @@ func (client *AccountsClient) Delete(ctx context.Conte
 	var err error
 	const operationName = "AccountsClient.Delete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return AccountsClientDeleteResponse{}, err
@@ -456,8 +446,6 @@ func (client *AccountsClient) failover(ctx context.Con
 	var err error
 	const operationName = "AccountsClient.BeginFailover"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.failoverCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return nil, err
@@ -515,8 +503,6 @@ func (client *AccountsClient) GetCustomerInitiatedMigr
 	var err error
 	const operationName = "AccountsClient.GetCustomerInitiatedMigration"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCustomerInitiatedMigrationCreateRequest(ctx, resourceGroupName, accountName, migrationName, options)
 	if err != nil {
 		return AccountsClientGetCustomerInitiatedMigrationResponse{}, err
@@ -585,8 +571,6 @@ func (client *AccountsClient) GetProperties(ctx contex
 	var err error
 	const operationName = "AccountsClient.GetProperties"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getPropertiesCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return AccountsClientGetPropertiesResponse{}, err
@@ -679,8 +663,6 @@ func (client *AccountsClient) hierarchicalNamespaceMig
 	var err error
 	const operationName = "AccountsClient.BeginHierarchicalNamespaceMigration"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.hierarchicalNamespaceMigrationCreateRequest(ctx, resourceGroupName, accountName, requestType, options)
 	if err != nil {
 		return nil, err
@@ -791,8 +773,6 @@ func (client *AccountsClient) ListAccountSAS(ctx conte
 	var err error
 	const operationName = "AccountsClient.ListAccountSAS"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listAccountSASCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return AccountsClientListAccountSASResponse{}, err
@@ -920,8 +900,6 @@ func (client *AccountsClient) ListKeys(ctx context.Con
 	var err error
 	const operationName = "AccountsClient.ListKeys"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listKeysCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return AccountsClientListKeysResponse{}, err
@@ -989,8 +967,6 @@ func (client *AccountsClient) ListServiceSAS(ctx conte
 	var err error
 	const operationName = "AccountsClient.ListServiceSAS"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.listServiceSASCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return AccountsClientListServiceSASResponse{}, err
@@ -1058,8 +1034,6 @@ func (client *AccountsClient) RegenerateKey(ctx contex
 	var err error
 	const operationName = "AccountsClient.RegenerateKey"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.regenerateKeyCreateRequest(ctx, resourceGroupName, accountName, regenerateKey, options)
 	if err != nil {
 		return AccountsClientRegenerateKeyResponse{}, err
@@ -1150,8 +1124,6 @@ func (client *AccountsClient) restoreBlobRanges(ctx co
 	var err error
 	const operationName = "AccountsClient.BeginRestoreBlobRanges"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.restoreBlobRangesCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -1209,8 +1181,6 @@ func (client *AccountsClient) RevokeUserDelegationKeys
 	var err error
 	const operationName = "AccountsClient.RevokeUserDelegationKeys"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.revokeUserDelegationKeysCreateRequest(ctx, resourceGroupName, accountName, options)
 	if err != nil {
 		return AccountsClientRevokeUserDelegationKeysResponse{}, err
@@ -1270,8 +1240,6 @@ func (client *AccountsClient) Update(ctx context.Conte
 	var err error
 	const operationName = "AccountsClient.Update"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.updateCreateRequest(ctx, resourceGroupName, accountName, parameters, options)
 	if err != nil {
 		return AccountsClientUpdateResponse{}, err
