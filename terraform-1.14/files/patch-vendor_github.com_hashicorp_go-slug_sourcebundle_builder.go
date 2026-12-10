--- vendor/github.com/hashicorp/go-slug/sourcebundle/builder.go.orig	2026-08-25 13:33:58 UTC
+++ vendor/github.com/hashicorp/go-slug/sourcebundle/builder.go
@@ -298,8 +298,6 @@ func (b *Builder) resolvePending(ctx context.Context) 
 		b.mu.Unlock()
 	}()
 
-	trace := buildTraceFromContext(ctx)
-
 	// We'll just keep iterating until we've depleted our queues.
 	// Note that the order of operations isn't actually important here and
 	// so we're consuming the "queues" in LIFO order instead of FIFO order,
@@ -415,9 +413,6 @@ func (b *Builder) resolvePending(ctx context.Context) 
 				b.analyzed[artifact] = struct{}{}
 				if len(moreDiags) != 0 {
 					moreDiags = moreDiags.inRemoteSourcePackage(pkgAddr)
-					if cb := trace.Diagnostics; cb != nil {
-						cb(ctx, moreDiags)
-					}
 				}
 				diags = append(diags, moreDiags...)
 				if diags.HasErrors() {
@@ -433,39 +428,20 @@ func (b *Builder) findRegistryPackageSource(ctx contex
 func (b *Builder) findRegistryPackageSource(ctx context.Context, sourceAddr sourceaddrs.RegistrySource, allowedVersions versions.Set) (sourceaddrs.RemoteSource, error) {
 	// NOTE: This expects to be called while b.mu is already locked.
 
-	trace := buildTraceFromContext(ctx)
-
 	pkgAddr := sourceAddr.Package()
 	availablePackageInfos, ok := b.registryPackageVersions[pkgAddr]
 	var availableVersions versions.List
 	if !ok {
-		var reqCtx context.Context
-		if cb := trace.RegistryPackageVersionsStart; cb != nil {
-			reqCtx = cb(ctx, pkgAddr)
-		}
-		if reqCtx == nil {
-			reqCtx = ctx
-		}
-
-		resp, err := b.registryClient.ModulePackageVersions(reqCtx, pkgAddr)
+		resp, err := b.registryClient.ModulePackageVersions(ctx, pkgAddr)
 		if err != nil {
-			if cb := trace.RegistryPackageVersionsFailure; cb != nil {
-				cb(reqCtx, pkgAddr, err)
-			}
 			return sourceaddrs.RemoteSource{}, fmt.Errorf("failed to query available versions for %s: %w", pkgAddr, err)
 		}
 
 		availablePackageInfos = resp.Versions
 		b.registryPackageVersions[pkgAddr] = resp.Versions
 		availableVersions = extractVersionListFromResponse(availablePackageInfos)
-		if cb := trace.RegistryPackageVersionsSuccess; cb != nil {
-			cb(reqCtx, pkgAddr, availableVersions)
-		}
 	} else {
 		availableVersions = extractVersionListFromResponse(availablePackageInfos)
-		if cb := trace.RegistryPackageVersionsAlready; cb != nil {
-			cb(ctx, pkgAddr, availableVersions)
-		}
 	}
 
 	selectedVersion := availableVersions.NewestInSet(allowedVersions)
@@ -479,19 +455,8 @@ func (b *Builder) findRegistryPackageSource(ctx contex
 	}
 	realSourceAddr, ok := b.resolvedRegistry[pkgVer]
 	if !ok {
-		var reqCtx context.Context
-		if cb := trace.RegistryPackageSourceStart; cb != nil {
-			reqCtx = cb(ctx, pkgAddr, selectedVersion)
-		}
-		if reqCtx == nil {
-			reqCtx = ctx
-		}
-
-		resp, err := b.registryClient.ModulePackageSourceAddr(reqCtx, pkgAddr, selectedVersion)
+		resp, err := b.registryClient.ModulePackageSourceAddr(ctx, pkgAddr, selectedVersion)
 		if err != nil {
-			if cb := trace.RegistryPackageSourceFailure; cb != nil {
-				cb(reqCtx, pkgAddr, selectedVersion, err)
-			}
 			return sourceaddrs.RemoteSource{}, fmt.Errorf("failed to find real source address for %s %s: %w", pkgAddr, selectedVersion, err)
 		}
 		realSourceAddr = resp.SourceAddr
@@ -514,14 +479,6 @@ func (b *Builder) findRegistryPackageSource(ctx contex
 			}
 		}
 		b.packageVersionDeprecations[pkgVer] = deprecation
-
-		if cb := trace.RegistryPackageSourceSuccess; cb != nil {
-			cb(reqCtx, pkgAddr, selectedVersion, realSourceAddr)
-		}
-	} else {
-		if cb := trace.RegistryPackageSourceAlready; cb != nil {
-			cb(ctx, pkgAddr, selectedVersion, realSourceAddr)
-		}
 	}
 
 	// If our original source address had its own sub-path component then we
@@ -583,36 +540,12 @@ func (b *Builder) ensureRemotePackage(ctx context.Cont
 func (b *Builder) ensureRemotePackage(ctx context.Context, pkgAddr sourceaddrs.RemotePackage) (localDir string, err error) {
 	// NOTE: This expects to be called while b.mu is already locked.
 
-	trace := buildTraceFromContext(ctx)
-
 	existingDir, ok := b.remotePackageDirs[pkgAddr]
 	if ok {
 		// We already have this package, so there's nothing more to do.
-		if cb := trace.RemotePackageDownloadAlready; cb != nil {
-			cb(ctx, pkgAddr)
-		}
 		return existingDir, nil
 	}
 
-	var reqCtx context.Context
-	if cb := trace.RemotePackageDownloadStart; cb != nil {
-		reqCtx = cb(ctx, pkgAddr)
-	}
-	if reqCtx == nil {
-		reqCtx = ctx
-	}
-	defer func() {
-		if err == nil {
-			if cb := trace.RemotePackageDownloadSuccess; cb != nil {
-				cb(reqCtx, pkgAddr)
-			}
-		} else {
-			if cb := trace.RemotePackageDownloadFailure; cb != nil {
-				cb(reqCtx, pkgAddr, err)
-			}
-		}
-	}()
-
 	// We'll eventually name our local directory after a checksum of its
 	// content, but we don't know its content yet so we'll use a temporary
 	// name while we work on getting it populated.
@@ -621,7 +554,7 @@ func (b *Builder) ensureRemotePackage(ctx context.Cont
 		return "", fmt.Errorf("failed to create new package directory: %w", err)
 	}
 
-	response, err := b.fetcher.FetchSourcePackage(reqCtx, pkgAddr.SourceType(), pkgAddr.URL(), workDir)
+	response, err := b.fetcher.FetchSourcePackage(ctx, pkgAddr.SourceType(), pkgAddr.URL(), workDir)
 	if err != nil {
 		return "", fmt.Errorf("failed to fetch package: %w", err)
 	}
