--- vendor/github.com/aws/aws-sdk-go-v2/service/entityresolution/deserializers.go.orig	2026-12-10 21:44:19 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/entityresolution/deserializers.go
@@ -16,7 +16,6 @@ import (
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strings"
