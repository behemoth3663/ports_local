--- vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/deployments_client.go.orig	2026-12-19 22:24:56 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources/deployments_client.go
@@ -55,8 +55,6 @@ func (client *DeploymentsClient) CalculateTemplateHash
 	var err error
 	const operationName = "DeploymentsClient.CalculateTemplateHash"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.calculateTemplateHashCreateRequest(ctx, templateParam, options)
 	if err != nil {
 		return DeploymentsClientCalculateTemplateHashResponse{}, err
@@ -112,8 +110,6 @@ func (client *DeploymentsClient) Cancel(ctx context.Co
 	var err error
 	const operationName = "DeploymentsClient.Cancel"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelCreateRequest(ctx, resourceGroupName, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCancelResponse{}, err
@@ -169,8 +165,6 @@ func (client *DeploymentsClient) CancelAtManagementGro
 	var err error
 	const operationName = "DeploymentsClient.CancelAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCancelAtManagementGroupScopeResponse{}, err
@@ -222,8 +216,6 @@ func (client *DeploymentsClient) CancelAtScope(ctx con
 	var err error
 	const operationName = "DeploymentsClient.CancelAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelAtScopeCreateRequest(ctx, scope, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCancelAtScopeResponse{}, err
@@ -271,8 +263,6 @@ func (client *DeploymentsClient) CancelAtSubscriptionS
 	var err error
 	const operationName = "DeploymentsClient.CancelAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelAtSubscriptionScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCancelAtSubscriptionScopeResponse{}, err
@@ -323,8 +313,6 @@ func (client *DeploymentsClient) CancelAtTenantScope(c
 	var err error
 	const operationName = "DeploymentsClient.CancelAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.cancelAtTenantScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCancelAtTenantScopeResponse{}, err
@@ -369,8 +357,6 @@ func (client *DeploymentsClient) CheckExistence(ctx co
 	var err error
 	const operationName = "DeploymentsClient.CheckExistence"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceCreateRequest(ctx, resourceGroupName, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCheckExistenceResponse{}, err
@@ -423,8 +409,6 @@ func (client *DeploymentsClient) CheckExistenceAtManag
 	var err error
 	const operationName = "DeploymentsClient.CheckExistenceAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCheckExistenceAtManagementGroupScopeResponse{}, err
@@ -473,8 +457,6 @@ func (client *DeploymentsClient) CheckExistenceAtScope
 	var err error
 	const operationName = "DeploymentsClient.CheckExistenceAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceAtScopeCreateRequest(ctx, scope, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCheckExistenceAtScopeResponse{}, err
@@ -519,8 +501,6 @@ func (client *DeploymentsClient) CheckExistenceAtSubsc
 	var err error
 	const operationName = "DeploymentsClient.CheckExistenceAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceAtSubscriptionScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCheckExistenceAtSubscriptionScopeResponse{}, err
@@ -568,8 +548,6 @@ func (client *DeploymentsClient) CheckExistenceAtTenan
 	var err error
 	const operationName = "DeploymentsClient.CheckExistenceAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.checkExistenceAtTenantScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientCheckExistenceAtTenantScopeResponse{}, err
@@ -638,8 +616,6 @@ func (client *DeploymentsClient) createOrUpdate(ctx co
 	var err error
 	const operationName = "DeploymentsClient.BeginCreateOrUpdate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateCreateRequest(ctx, resourceGroupName, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -720,8 +696,6 @@ func (client *DeploymentsClient) createOrUpdateAtManag
 	var err error
 	const operationName = "DeploymentsClient.BeginCreateOrUpdateAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -796,8 +770,6 @@ func (client *DeploymentsClient) createOrUpdateAtScope
 	var err error
 	const operationName = "DeploymentsClient.BeginCreateOrUpdateAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateAtScopeCreateRequest(ctx, scope, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -870,8 +842,6 @@ func (client *DeploymentsClient) createOrUpdateAtSubsc
 	var err error
 	const operationName = "DeploymentsClient.BeginCreateOrUpdateAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateAtSubscriptionScopeCreateRequest(ctx, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -946,8 +916,6 @@ func (client *DeploymentsClient) createOrUpdateAtTenan
 	var err error
 	const operationName = "DeploymentsClient.BeginCreateOrUpdateAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.createOrUpdateAtTenantScopeCreateRequest(ctx, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -1030,8 +998,6 @@ func (client *DeploymentsClient) deleteOperation(ctx c
 	var err error
 	const operationName = "DeploymentsClient.BeginDelete"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteCreateRequest(ctx, resourceGroupName, deploymentName, options)
 	if err != nil {
 		return nil, err
@@ -1118,8 +1084,6 @@ func (client *DeploymentsClient) deleteAtManagementGro
 	var err error
 	const operationName = "DeploymentsClient.BeginDeleteAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, options)
 	if err != nil {
 		return nil, err
@@ -1202,8 +1166,6 @@ func (client *DeploymentsClient) deleteAtScope(ctx con
 	var err error
 	const operationName = "DeploymentsClient.BeginDeleteAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteAtScopeCreateRequest(ctx, scope, deploymentName, options)
 	if err != nil {
 		return nil, err
@@ -1282,8 +1244,6 @@ func (client *DeploymentsClient) deleteAtSubscriptionS
 	var err error
 	const operationName = "DeploymentsClient.BeginDeleteAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteAtSubscriptionScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return nil, err
@@ -1365,8 +1325,6 @@ func (client *DeploymentsClient) deleteAtTenantScope(c
 	var err error
 	const operationName = "DeploymentsClient.BeginDeleteAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.deleteAtTenantScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return nil, err
@@ -1412,8 +1370,6 @@ func (client *DeploymentsClient) ExportTemplate(ctx co
 	var err error
 	const operationName = "DeploymentsClient.ExportTemplate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.exportTemplateCreateRequest(ctx, resourceGroupName, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientExportTemplateResponse{}, err
@@ -1477,8 +1433,6 @@ func (client *DeploymentsClient) ExportTemplateAtManag
 	var err error
 	const operationName = "DeploymentsClient.ExportTemplateAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.exportTemplateAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientExportTemplateAtManagementGroupScopeResponse{}, err
@@ -1538,8 +1492,6 @@ func (client *DeploymentsClient) ExportTemplateAtScope
 	var err error
 	const operationName = "DeploymentsClient.ExportTemplateAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.exportTemplateAtScopeCreateRequest(ctx, scope, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientExportTemplateAtScopeResponse{}, err
@@ -1595,8 +1547,6 @@ func (client *DeploymentsClient) ExportTemplateAtSubsc
 	var err error
 	const operationName = "DeploymentsClient.ExportTemplateAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.exportTemplateAtSubscriptionScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientExportTemplateAtSubscriptionScopeResponse{}, err
@@ -1655,8 +1605,6 @@ func (client *DeploymentsClient) ExportTemplateAtTenan
 	var err error
 	const operationName = "DeploymentsClient.ExportTemplateAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.exportTemplateAtTenantScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientExportTemplateAtTenantScopeResponse{}, err
@@ -1711,8 +1659,6 @@ func (client *DeploymentsClient) Get(ctx context.Conte
 	var err error
 	const operationName = "DeploymentsClient.Get"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getCreateRequest(ctx, resourceGroupName, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientGetResponse{}, err
@@ -1776,8 +1722,6 @@ func (client *DeploymentsClient) GetAtManagementGroupS
 	var err error
 	const operationName = "DeploymentsClient.GetAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientGetAtManagementGroupScopeResponse{}, err
@@ -1836,8 +1780,6 @@ func (client *DeploymentsClient) GetAtScope(ctx contex
 	var err error
 	const operationName = "DeploymentsClient.GetAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtScopeCreateRequest(ctx, scope, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientGetAtScopeResponse{}, err
@@ -1893,8 +1835,6 @@ func (client *DeploymentsClient) GetAtSubscriptionScop
 	var err error
 	const operationName = "DeploymentsClient.GetAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtSubscriptionScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientGetAtSubscriptionScopeResponse{}, err
@@ -1953,8 +1893,6 @@ func (client *DeploymentsClient) GetAtTenantScope(ctx 
 	var err error
 	const operationName = "DeploymentsClient.GetAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.getAtTenantScopeCreateRequest(ctx, deploymentName, options)
 	if err != nil {
 		return DeploymentsClientGetAtTenantScopeResponse{}, err
@@ -2338,8 +2276,6 @@ func (client *DeploymentsClient) validate(ctx context.
 	var err error
 	const operationName = "DeploymentsClient.BeginValidate"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateCreateRequest(ctx, resourceGroupName, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2420,8 +2356,6 @@ func (client *DeploymentsClient) validateAtManagementG
 	var err error
 	const operationName = "DeploymentsClient.BeginValidateAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2498,8 +2432,6 @@ func (client *DeploymentsClient) validateAtScope(ctx c
 	var err error
 	const operationName = "DeploymentsClient.BeginValidateAtScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateAtScopeCreateRequest(ctx, scope, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2572,8 +2504,6 @@ func (client *DeploymentsClient) validateAtSubscriptio
 	var err error
 	const operationName = "DeploymentsClient.BeginValidateAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateAtSubscriptionScopeCreateRequest(ctx, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2649,8 +2579,6 @@ func (client *DeploymentsClient) validateAtTenantScope
 	var err error
 	const operationName = "DeploymentsClient.BeginValidateAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.validateAtTenantScopeCreateRequest(ctx, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2721,8 +2649,6 @@ func (client *DeploymentsClient) whatIf(ctx context.Co
 	var err error
 	const operationName = "DeploymentsClient.BeginWhatIf"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.whatIfCreateRequest(ctx, resourceGroupName, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2804,8 +2730,6 @@ func (client *DeploymentsClient) whatIfAtManagementGro
 	var err error
 	const operationName = "DeploymentsClient.BeginWhatIfAtManagementGroupScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.whatIfAtManagementGroupScopeCreateRequest(ctx, groupID, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2880,8 +2804,6 @@ func (client *DeploymentsClient) whatIfAtSubscriptionS
 	var err error
 	const operationName = "DeploymentsClient.BeginWhatIfAtSubscriptionScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.whatIfAtSubscriptionScopeCreateRequest(ctx, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
@@ -2956,8 +2878,6 @@ func (client *DeploymentsClient) whatIfAtTenantScope(c
 	var err error
 	const operationName = "DeploymentsClient.BeginWhatIfAtTenantScope"
 	ctx = context.WithValue(ctx, runtime.CtxAPINameKey{}, operationName)
-	ctx, endSpan := runtime.StartSpan(ctx, operationName, client.internal.Tracer(), nil)
-	defer func() { endSpan(err) }()
 	req, err := client.whatIfAtTenantScopeCreateRequest(ctx, deploymentName, parameters, options)
 	if err != nil {
 		return nil, err
