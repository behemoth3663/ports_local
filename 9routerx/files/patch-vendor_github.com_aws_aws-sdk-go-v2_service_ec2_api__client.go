--- vendor/github.com/aws/aws-sdk-go-v2/service/ec2/api_client.go.orig	2026-12-10 21:44:26 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/ec2/api_client.go
@@ -26,7 +26,6 @@ import (
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
 	smithyrand "github.com/aws/smithy-go/rand"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net"
 	"net/http"
