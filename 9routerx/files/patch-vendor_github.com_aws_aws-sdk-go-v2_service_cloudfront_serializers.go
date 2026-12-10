--- vendor/github.com/aws/aws-sdk-go-v2/service/cloudfront/serializers.go.orig	2026-12-10 21:44:45 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/cloudfront/serializers.go
@@ -11,7 +11,6 @@ import (
 	"github.com/aws/smithy-go/encoding/httpbinding"
 	smithyxml "github.com/aws/smithy-go/encoding/xml"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"math"
 )
