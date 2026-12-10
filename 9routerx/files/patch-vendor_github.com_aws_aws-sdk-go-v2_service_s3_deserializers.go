--- vendor/github.com/aws/aws-sdk-go-v2/service/s3/deserializers.go.orig	2026-10-09 22:59:52 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/s3/deserializers.go
@@ -20,7 +20,6 @@ import (
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strconv"
