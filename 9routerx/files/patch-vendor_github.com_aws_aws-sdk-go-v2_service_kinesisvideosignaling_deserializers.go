--- vendor/github.com/aws/aws-sdk-go-v2/service/kinesisvideosignaling/deserializers.go.orig	2026-12-10 21:45:01 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/kinesisvideosignaling/deserializers.go
@@ -13,7 +13,6 @@ import (
 	smithyio "github.com/aws/smithy-go/io"
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strings"
