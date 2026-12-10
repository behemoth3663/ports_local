--- vendor/github.com/aws/aws-sdk-go-v2/service/workspacesinstances/deserializers.go.orig	2026-12-10 21:44:45 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/workspacesinstances/deserializers.go
@@ -10,7 +10,6 @@ import (
 	smithycbor "github.com/aws/smithy-go/encoding/cbor"
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"io"
 	"strings"
