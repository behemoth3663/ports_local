--- vendor/github.com/aws/aws-sdk-go-v2/service/bedrockagentcore/serializers.go.orig	2026-12-10 21:44:51 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/bedrockagentcore/serializers.go
@@ -14,7 +14,6 @@ import (
 	smithyjson "github.com/aws/smithy-go/encoding/json"
 	"github.com/aws/smithy-go/middleware"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"math"
 )
