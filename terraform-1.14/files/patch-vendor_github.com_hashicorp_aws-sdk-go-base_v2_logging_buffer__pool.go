--- vendor/github.com/hashicorp/aws-sdk-go-base/v2/logging/buffer_pool.go.orig	2026-10-15 18:19:33 UTC
+++ vendor/github.com/hashicorp/aws-sdk-go-base/v2/logging/buffer_pool.go
@@ -9,6 +9,13 @@ import (
 	"sync"
 )
 
+const MaxResponseBodyLen = 4096
+const maxRequestBodyLen = 4096
+
+func bodyLogBufferSize(n int) int {
+	return n
+}
+
 var (
 	ResponseBufferPool = newBufferPool(bodyLogBufferSize(MaxResponseBodyLen))
 	requestBufferPool  = newBufferPool(bodyLogBufferSize(maxRequestBodyLen))
