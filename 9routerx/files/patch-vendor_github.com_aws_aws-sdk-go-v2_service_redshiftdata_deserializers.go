--- vendor/github.com/aws/aws-sdk-go-v2/service/redshiftdata/deserializers.go.orig	2026-12-10 21:44:23 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/redshiftdata/deserializers.go
@@ -15,7 +15,6 @@ import (
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"math"
