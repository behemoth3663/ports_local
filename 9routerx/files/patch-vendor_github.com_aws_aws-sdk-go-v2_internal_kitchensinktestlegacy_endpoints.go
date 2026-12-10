--- vendor/github.com/aws/aws-sdk-go-v2/internal/kitchensinktestlegacy/endpoints.go.orig	2026-10-09 22:59:52 UTC
+++ vendor/github.com/aws/aws-sdk-go-v2/internal/kitchensinktestlegacy/endpoints.go
@@ -16,7 +16,6 @@ import (
 	"github.com/aws/smithy-go/endpoints/private/bdd"
 	"github.com/aws/smithy-go/endpoints/private/rulesfn"
 	"github.com/aws/smithy-go/middleware"
-	"github.com/aws/smithy-go/tracing"
 	smithyhttp "github.com/aws/smithy-go/transport/http"
 	"net/http"
 	"net/url"
