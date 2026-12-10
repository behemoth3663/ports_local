--- vendor/github.com/aws/aws-sdk-go-v2/service/entityresolution/serializers.go.orig	2026-12-10 21:44:20 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/entityresolution/serializers.go
@@ -13,7 +13,6 @@ import (
 	"github.com/aws/smithy-go/encoding/httpbinding"
 	smithyjson "github.com/aws/smithy-go/encoding/json"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"strconv"
 	"strings"
