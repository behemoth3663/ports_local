--- vendor/github.com/aws/aws-sdk-go-v2/service/elasticbeanstalk/serializers.go.orig	2026-12-10 21:45:12 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/elasticbeanstalk/serializers.go
@@ -12,7 +12,6 @@ import (
 	"github.com/aws/smithy-go/encoding/httpbinding"
 	"github.com/aws/smithy-go/middleware"
 	smithytime "github.com/aws/smithy-go/time"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"path"
 )
