--- vendor/github.com/aws/aws-sdk-go-v2/service/sagemakerfeaturestoreruntime/api_client.go.orig	2026-12-10 21:44:32 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/sagemakerfeaturestoreruntime/api_client.go
@@ -22,7 +22,6 @@ import (
 	"github.com/aws/smithy-go/logging"
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"github.com/aws/smithy-go/transport/http/protocol/restjson1"
 	"net"
