--- vendor/github.com/aws/aws-sdk-go-v2/service/marketplacedeployment/deserializers.go.orig	2026-12-10 21:45:02 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/marketplacedeployment/deserializers.go
@@ -13,7 +13,6 @@ import (
 	smithyio "github.com/aws/smithy-go/io"
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strings"
