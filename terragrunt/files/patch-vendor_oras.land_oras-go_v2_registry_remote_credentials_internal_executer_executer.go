--- vendor/oras.land/oras-go/v2/registry/remote/credentials/internal/executer/executer.go.orig	2026-12-19 22:24:57 UTC
+++ vendor/oras.land/oras-go/v2/registry/remote/credentials/internal/executer/executer.go
@@ -24,8 +24,6 @@ import (
 	"io"
 	"os"
 	"os/exec"
-
-	"oras.land/oras-go/v2/registry/remote/credentials/trace"
 )
 
 // dockerDesktopHelperName is the name of the docker credentials helper
@@ -54,14 +52,7 @@ func (c *executable) Execute(ctx context.Context, inpu
 	cmd := exec.CommandContext(ctx, c.name, action)
 	cmd.Stdin = input
 	cmd.Stderr = os.Stderr
-	trace := trace.ContextExecutableTrace(ctx)
-	if trace != nil && trace.ExecuteStart != nil {
-		trace.ExecuteStart(c.name, action)
-	}
 	output, err := cmd.Output()
-	if trace != nil && trace.ExecuteDone != nil {
-		trace.ExecuteDone(c.name, action, err)
-	}
 	if err != nil {
 		switch execErr := err.(type) {
 		case *exec.ExitError:
