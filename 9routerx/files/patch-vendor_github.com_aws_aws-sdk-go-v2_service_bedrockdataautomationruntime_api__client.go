--- vendor/github.com/aws/aws-sdk-go-v2/service/bedrockdataautomationruntime/api_client.go.orig	2026-10-09 22:59:52 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/bedrockdataautomationruntime/api_client.go
@@ -24,7 +24,6 @@ import (
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
 	smithyrand "github.com/aws/smithy-go/rand"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"github.com/aws/smithy-go/transport/http/protocol/awsjson"
 	"net"
