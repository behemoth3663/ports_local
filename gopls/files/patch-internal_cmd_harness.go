--- internal/cmd/harness.go.orig	2026-12-04 19:54:01 UTC
+++ internal/cmd/harness.go
@@ -112,7 +112,6 @@ func Main() {
 
 		ctx = debug.WithInstance(ctx, app.OTel)
 
-		countSubcommand(cmd)
 		return cmd.Run(ctx, cmdFlags.Args()...)
 	})
 	if err != nil {
