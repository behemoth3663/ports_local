--- vendor/github.com/aws/aws-sdk-go-v2/service/pricingplanmanager/endpoints.go.orig	2026-12-10 21:44:22 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/service/pricingplanmanager/endpoints.go
@@ -17,7 +17,6 @@ import (
 	"github.com/aws/smithy-go/endpoints/private/bdd"
 	"github.com/aws/smithy-go/endpoints/private/rulesfn"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 	"net/url"
