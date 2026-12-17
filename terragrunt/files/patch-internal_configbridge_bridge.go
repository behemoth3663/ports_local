--- internal/configbridge/bridge.go.orig	1979-11-29 21:00:00 UTC
+++ internal/configbridge/bridge.go
@@ -117,7 +117,6 @@ func populateFromOpts(pctx *config.ParsingContext, opt
 	pctx.Headless = opts.Headless
 	pctx.BackendBootstrap = opts.BackendBootstrap
 	pctx.CheckDependentUnits = opts.CheckDependentUnits
-	pctx.Telemetry = opts.Telemetry
 	pctx.NoStackValidate = opts.NoStackValidate
 	pctx.NoCAS = opts.NoCAS
 	pctx.CASCloneDepth = opts.CASCloneDepth
@@ -135,7 +134,6 @@ func ShellRunOptsFromOpts(e vexec.Exec, env map[string
 func ShellRunOptsFromOpts(e vexec.Exec, env map[string]string, opts *options.TerragruntOptions) *shell.ShellOptions {
 	s := shell.NewShellOptions(env).
 		WithWorkingDir(opts.WorkingDir).
-		WithTelemetry(opts.Telemetry).
 		WithEngine(opts.EngineConfig, opts.EngineOptions).
 		WithTFPath(tfimpl.BinaryOrDefault(e, opts.TFPath)).
 		WithRootWorkingDir(opts.RootWorkingDir).
@@ -267,7 +265,6 @@ func NewRunOptions(opts *options.TerragruntOptions, im
 	runOpts.AutoInit = opts.AutoInit
 	runOpts.AutoRetry = opts.AutoRetry
 	runOpts.BackendBootstrap = opts.BackendBootstrap
-	runOpts.Telemetry = opts.Telemetry
 	runOpts.AuthProviderCmd = opts.AuthProviderCmd
 	runOpts.MaxFoldersToCheck = opts.MaxFoldersToCheck
 	runOpts.FailIfBucketCreationRequired = opts.FailIfBucketCreationRequired
