--- vendor/github.com/aws/aws-sdk-go-v2/service/licensemanagerlinuxsubscriptions/api_client.go.orig	2026-12-10 21:45:06 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/licensemanagerlinuxsubscriptions/api_client.go
@@ -21,7 +21,6 @@ import (
 	"github.com/aws/smithy-go/logging"
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net"
 	"net/http"
