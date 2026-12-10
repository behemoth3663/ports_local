--- vendor/github.com/aws/aws-sdk-go-v2/service/kinesisvideosignaling/auth.go.orig	2026-12-10 21:45:01 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/kinesisvideosignaling/auth.go
@@ -10,7 +10,6 @@ import (
 	smithyauth "github.com/aws/smithy-go/auth"
 	"github.com/aws/smithy-go/metrics"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"slices"
 	"strings"
