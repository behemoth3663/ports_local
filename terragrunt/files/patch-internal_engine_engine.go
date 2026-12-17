--- internal/engine/engine.go.orig	1979-11-29 21:00:00 UTC
+++ internal/engine/engine.go
@@ -7,7 +7,6 @@ import (
 	"encoding/json"
 	"fmt"
 	"io"
-	"maps"
 	"os"
 	"path/filepath"
 	"strings"
@@ -22,7 +21,6 @@ import (
 	"github.com/gruntwork-io/terragrunt/internal/experiment"
 	"github.com/gruntwork-io/terragrunt/internal/github"
 	"github.com/gruntwork-io/terragrunt/internal/os/signal"
-	"github.com/gruntwork-io/terragrunt/internal/telemetry"
 	"github.com/gruntwork-io/terragrunt/internal/venv"
 	"github.com/gruntwork-io/terragrunt/internal/vexec"
 	"github.com/gruntwork-io/terragrunt/internal/vfs"
@@ -236,17 +234,14 @@ func Run(
 
 	var output *util.CmdOutput
 
-	runErr := telemetry.TelemeterFromContext(ctx).Collect(ctx, l, "engine_run", map[string]any{
-		"command":            execOptions.Command,
-		"cache_dir":          cacheDir,
-		"engine_initialized": found,
-	}, func(runCtx context.Context, l log.Logger) error {
+	_ = found
+	runErr := func(runCtx context.Context, l log.Logger) error {
 		var invokeErr error
 
 		output, invokeErr = invoke(runCtx, l, v, execOptions, instance.engineClient)
 
 		return invokeErr
-	})
+	}(ctx, l)
 	if runErr != nil {
 		return nil, runErr
 	}
@@ -314,10 +309,7 @@ func downloadEngine(
 		return nil
 	}
 
-	return telemetry.TelemeterFromContext(ctx).Collect(ctx, l, "engine_download", map[string]any{
-		"source":  e.Source,
-		"version": e.Version,
-	}, func(ctx context.Context, l log.Logger) error {
+	return func(ctx context.Context, l log.Logger) error {
 		// If source is empty, we cannot download the engine
 		// This indicates an engine block was configured but source was not provided
 		if e.Source == "" {
@@ -415,7 +407,7 @@ func downloadEngine(
 		l.Infof("Engine available as %s", path)
 
 		return nil
-	})
+	}(ctx, l)
 }
 
 func lastReleaseVersion(
@@ -821,11 +813,7 @@ func createEngine(
 		pluginClient *plugin.Client
 	)
 
-	err := telemetry.TelemeterFromContext(ctx).Collect(ctx, l, "engine_create", map[string]any{
-		"source":    execOptions.EngineConfig.Source,
-		"version":   execOptions.EngineConfig.Version,
-		"cache_dir": execOptions.CacheDir,
-	}, func(ctx context.Context, l log.Logger) error {
+	err := func(ctx context.Context, l log.Logger) error {
 		path, err := engineDir(v, execOptions)
 		if err != nil {
 			return err
@@ -928,7 +916,7 @@ func createEngine(
 		pluginClient = client
 
 		return nil
-	})
+	}(ctx, l)
 	if err != nil {
 		return nil, nil, err
 	}
@@ -946,10 +934,7 @@ func invoke(
 ) (*util.CmdOutput, error) {
 	var result *util.CmdOutput
 
-	err := telemetry.TelemeterFromContext(ctx).Collect(ctx, l, "engine_invoke", map[string]any{
-		"command":   runOptions.Command,
-		"cache_dir": runOptions.CacheDir,
-	}, func(ctx context.Context, l log.Logger) error {
+	err := func(ctx context.Context, l log.Logger) error {
 		l = l.WithField(placeholders.TFPathKeyName, "engine")
 
 		meta, err := ConvertMetaToProtobuf(runOptions.EngineConfig.Meta)
@@ -958,10 +943,6 @@ func invoke(
 		}
 
 		envVars := v.Env
-		if traceParent := telemetry.TraceParentFromContext(ctx, nil); traceParent != "" {
-			envVars = maps.Clone(v.Env)
-			envVars[telemetry.TraceParentEnv] = traceParent
-		}
 
 		response, err := (*client).Run(ctx, &proto.RunRequest{
 			Command:           runOptions.Command,
@@ -1086,7 +1067,7 @@ func invoke(
 		result = &output
 
 		return nil
-	})
+	}(ctx, l)
 	if err != nil {
 		return nil, err
 	}
@@ -1133,9 +1114,7 @@ func initialize(
 	runOptions *ExecutionOptions,
 	client *proto.EngineClient,
 ) error {
-	return telemetry.TelemeterFromContext(ctx).Collect(ctx, l, "engine_initialize", map[string]any{
-		"cache_dir": runOptions.CacheDir,
-	}, func(ctx context.Context, l log.Logger) error {
+	return func(ctx context.Context, l log.Logger) error {
 		meta, err := ConvertMetaToProtobuf(runOptions.EngineConfig.Meta)
 		if err != nil {
 			return err
@@ -1199,7 +1178,7 @@ func initialize(
 
 			return outputLine, nil
 		})
-	})
+	}(ctx, l)
 }
 
 // ErrEngineShutdownFailed is wrapped by the error returned when the engine's Shutdown call exits with a non-zero code.
@@ -1213,9 +1192,7 @@ func shutdown(
 	runOptions *ExecutionOptions,
 	terragruntEngine *proto.EngineClient,
 ) error {
-	return telemetry.TelemeterFromContext(ctx).Collect(ctx, l, "engine_shutdown", map[string]any{
-		"cache_dir": runOptions.CacheDir,
-	}, func(ctx context.Context, l log.Logger) error {
+	return func(ctx context.Context, l log.Logger) error {
 		meta, err := ConvertMetaToProtobuf(runOptions.EngineConfig.Meta)
 		if err != nil {
 			return err
@@ -1282,7 +1259,7 @@ func shutdown(
 
 			return outputLine, nil
 		})
-	})
+	}(ctx, l)
 }
 
 // OutputLine represents the output from the engine
