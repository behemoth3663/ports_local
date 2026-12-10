--- vendor/github.com/aws/aws-sdk-go-v2/service/s3/serializers.go.orig	2026-12-10 21:44:42 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/s3/serializers.go
@@ -12,7 +12,6 @@ import (
 	smithyxml "github.com/aws/smithy-go/encoding/xml"
 	"github.com/aws/smithy-go/middleware"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 	"strconv"
