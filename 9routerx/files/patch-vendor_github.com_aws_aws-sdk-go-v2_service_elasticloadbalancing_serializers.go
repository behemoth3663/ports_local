--- vendor/github.com/aws/aws-sdk-go-v2/service/elasticloadbalancing/serializers.go.orig	2026-12-10 21:44:55 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/elasticloadbalancing/serializers.go
@@ -11,7 +11,6 @@ import (
 	smithy "github.com/aws/smithy-go"
 	"github.com/aws/smithy-go/encoding/httpbinding"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"path"
 )
