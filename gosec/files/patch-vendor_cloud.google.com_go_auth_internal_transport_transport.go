--- vendor/cloud.google.com/go/auth/internal/transport/transport.go.orig	2026-12-16 02:06:15 UTC
+++ vendor/cloud.google.com/go/auth/internal/transport/transport.go
@@ -25,7 +25,6 @@ import (
 
 	"cloud.google.com/go/auth/credentials"
 	"cloud.google.com/go/auth/internal"
-	"go.opentelemetry.io/otel/attribute"
 )
 
 // knownKeys provides keys for reading telemetry attributes from Context.
@@ -40,21 +39,6 @@ var knownKeys = []string{
 	"gcp.client.artifact",
 	"gcp.client.language",
 	"url.domain",
-}
-
-// StaticTelemetryAttributes selectively converts known keys from a map of
-// strings to Open Telemetry attributes.
-func StaticTelemetryAttributes(m map[string]string) []attribute.KeyValue {
-	var staticAttrs []attribute.KeyValue
-	if m == nil {
-		return staticAttrs
-	}
-	for _, k := range knownKeys {
-		if v, ok := m[k]; ok {
-			staticAttrs = append(staticAttrs, attribute.String(k, v))
-		}
-	}
-	return staticAttrs
 }
 
 // CloneDetectOptions clones a user set detect option into some new memory that
