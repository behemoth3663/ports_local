--- vendor/github.com/aws/aws-sdk-go-v2/service/iotjobsdataplane/deserializers.go.orig	2026-12-10 21:44:49 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/iotjobsdataplane/deserializers.go
@@ -14,7 +14,6 @@ import (
 	smithyio "github.com/aws/smithy-go/io"
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strings"
