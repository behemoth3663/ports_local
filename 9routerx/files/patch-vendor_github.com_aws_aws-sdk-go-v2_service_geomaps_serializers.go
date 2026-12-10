--- vendor/github.com/aws/aws-sdk-go-v2/service/geomaps/serializers.go.orig	2026-12-10 21:44:31 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/geomaps/serializers.go
@@ -8,7 +8,6 @@ import (
 	smithy "github.com/aws/smithy-go"
 	"github.com/aws/smithy-go/encoding/httpbinding"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 )
 
