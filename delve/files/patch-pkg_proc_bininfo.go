--- pkg/proc/bininfo.go.orig	2026-12-18 07:44:42 UTC
+++ pkg/proc/bininfo.go
@@ -2635,11 +2635,6 @@ func loadBinaryInfoGoRuntimeSymTableElf(image *Image, 
 // are ignored because this is also called for binaries that were not produced
 // by the Go toolchain.
 func loadBinaryInfoGoRuntimeSymTableElf(image *Image, path string, elfFile *elf.File) {
-	defer func() {
-		if recover() != nil {
-			logflags.Bug.Inc()
-		}
-	}()
 	symTable, _, err := readPcLnTableElf(elfFile, path)
 	if err == nil {
 		image.symTable = symTable
@@ -2650,11 +2645,6 @@ func loadBinaryInfoGoRuntimeSymTableMacho(image *Image
 // are ignored because this is also called for binaries that were not produced
 // by the Go toolchain.
 func loadBinaryInfoGoRuntimeSymTableMacho(image *Image, path string, exe *macho.File) {
-	defer func() {
-		if recover() != nil {
-			logflags.Bug.Inc()
-		}
-	}()
 	symTable, _, err := readPcLnTableMacho(exe, path)
 	if err == nil {
 		image.symTable = symTable
@@ -2669,7 +2659,6 @@ func loadBinaryInfoGoRuntimeElf(bi *BinaryInfo, image 
 	defer func() {
 		ierr := recover()
 		if ierr != nil {
-			logflags.Bug.Inc()
 			err = fmt.Errorf("error loading binary info from Go runtime: %v", ierr)
 		}
 	}()
@@ -2725,7 +2714,6 @@ func loadBinaryInfoGoRuntimeMacho(bi *BinaryInfo, imag
 	defer func() {
 		ierr := recover()
 		if ierr != nil {
-			logflags.Bug.Inc()
 			err = fmt.Errorf("error loading binary info from Go runtime: %v", ierr)
 		}
 	}()
