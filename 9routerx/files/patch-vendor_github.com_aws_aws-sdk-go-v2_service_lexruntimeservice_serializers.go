--- vendor/github.com/aws/aws-sdk-go-v2/service/lexruntimeservice/serializers.go.orig	2026-12-10 21:45:02 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/lexruntimeservice/serializers.go
@@ -13,7 +13,6 @@ import (
 	smithyjson "github.com/aws/smithy-go/encoding/json"
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 )
 
