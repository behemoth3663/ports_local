--- vendor/github.com/aws/aws-sdk-go-v2/internal/kitchensinktestcborlegacy/serializers.go.orig	2026-10-09 22:59:52 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/internal/kitchensinktestcborlegacy/serializers.go
@@ -9,7 +9,6 @@ import (
 	smithy "github.com/aws/smithy-go"
 	smithycbor "github.com/aws/smithy-go/encoding/cbor"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 )
