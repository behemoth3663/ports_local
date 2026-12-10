--- vendor/github.com/aws/aws-sdk-go-v2/service/s3/options.go.orig	2026-12-10 21:44:42 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/s3/options.go
@@ -14,7 +14,6 @@ import (
 	"github.com/aws/smithy-go/logging"
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 )
