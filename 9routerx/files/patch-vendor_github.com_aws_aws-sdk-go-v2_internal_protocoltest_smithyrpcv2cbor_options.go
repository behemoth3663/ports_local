--- vendor/github.com/aws/aws-sdk-go-v2/internal/protocoltest/smithyrpcv2cbor/options.go.orig	2026-12-10 21:44:17 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/internal/protocoltest/smithyrpcv2cbor/options.go
@@ -8,7 +8,6 @@ import (
 	"github.com/aws/smithy-go/logging"
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 )
