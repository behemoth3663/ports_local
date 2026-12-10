--- vendor/github.com/aws/aws-sdk-go-v2/service/ssmcontacts/deserializers.go.orig	2026-12-10 21:45:01 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/ssmcontacts/deserializers.go
@@ -14,7 +14,6 @@ import (
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strings"
