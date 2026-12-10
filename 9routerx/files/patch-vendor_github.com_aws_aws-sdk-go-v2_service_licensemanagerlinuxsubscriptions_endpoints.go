--- vendor/github.com/aws/aws-sdk-go-v2/service/licensemanagerlinuxsubscriptions/endpoints.go.orig	2026-12-10 21:45:06 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/licensemanagerlinuxsubscriptions/endpoints.go
@@ -18,7 +18,6 @@ import (
 	"github.com/aws/smithy-go/endpoints/private/rulesfn"
 	"github.com/aws/smithy-go/middleware"
 	"github.com/aws/smithy-go/ptr"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 	"net/url"
