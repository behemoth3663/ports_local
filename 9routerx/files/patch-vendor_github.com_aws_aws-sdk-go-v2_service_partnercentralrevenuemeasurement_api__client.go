--- vendor/github.com/aws/aws-sdk-go-v2/service/partnercentralrevenuemeasurement/api_client.go.orig	2026-12-10 21:45:08 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/partnercentralrevenuemeasurement/api_client.go
@@ -25,7 +25,6 @@ import (
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
 	smithyrand "github.com/aws/smithy-go/rand"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"github.com/aws/smithy-go/transport/http/protocol/rpcv2"
 	"net"
