--- internal/cmd/subcommands.go.orig	2026-12-04 19:54:01 UTC
+++ internal/cmd/subcommands.go
@@ -35,7 +35,6 @@ func (s subcommands) Run(ctx context.Context, args ...
 	for _, c := range s {
 		if c.Name() == command {
 			fs := parseFlags(c, args)
-			countSubcommand(c)
 			return c.Run(ctx, fs.Args()...)
 		}
 	}
