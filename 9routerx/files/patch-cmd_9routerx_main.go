--- cmd/9routerx/main.go.orig	2026-12-10 21:24:06 UTC
+++ cmd/9routerx/main.go
@@ -26,6 +26,8 @@ import (
 	"9routerx/proxy/internal/updater"
 )
 
+var currentVersion = ""
+
 // binaryName lets the same executable answer to `opencode-go`, so a renamed
 // copy (or symlink) shows the matching name in help and errors.
 func binaryName() string {
@@ -93,18 +95,7 @@ func main() {
 				Name:  "version",
 				Usage: "Display version details and check for updates",
 				Action: func(cCtx *cli.Context) error {
-					info, err := updater.CheckUpdate(cCtx.Context)
-					if err != nil {
-						fmt.Printf("9routerx version %s (%s/%s)\nUpdate check failed: %v\n", updater.CurrentVersion, runtime.GOOS, runtime.GOARCH, err)
-						return nil
-					}
-					fmt.Printf("9routerx version %s (%s/%s)\n", info.CurrentVersion, info.OS, info.Arch)
-					fmt.Printf("Latest version: %s\n", info.LatestVersion)
-					if info.HasUpdate {
-						fmt.Printf("\n[UPDATE] v%s available — run '9routerx update'\nNotes: %s\n", info.LatestVersion, info.ReleaseNotes)
-					} else {
-						fmt.Println("App is up to date.")
-					}
+					fmt.Printf("9routerx version %s (%s/%s)\n", currentVersion, runtime.GOOS, runtime.GOARCH)
 					return nil
 				},
 			},
