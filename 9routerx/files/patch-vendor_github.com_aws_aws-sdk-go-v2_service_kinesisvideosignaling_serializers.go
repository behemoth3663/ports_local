--- vendor/github.com/aws/aws-sdk-go-v2/service/kinesisvideosignaling/serializers.go.orig	2026-12-10 21:45:01 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/kinesisvideosignaling/serializers.go
@@ -10,7 +10,6 @@ import (
 	"github.com/aws/smithy-go/encoding/httpbinding"
 	smithyjson "github.com/aws/smithy-go/encoding/json"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 )
 
