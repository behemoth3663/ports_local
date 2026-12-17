--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/poller.go.orig	2026-12-17 20:18:53 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/poller.go
@@ -10,7 +10,6 @@ import (
 	"flag"
 	"fmt"
 	"net/http"
-	"reflect"
 	"strings"
 	"time"
 
@@ -23,7 +22,6 @@ import (
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/internal/pollers/loc"
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/internal/pollers/op"
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/internal/shared"
-	"github.com/Azure/azure-sdk-for-go/sdk/azcore/tracing"
 	"github.com/Azure/azure-sdk-for-go/sdk/internal/poller"
 )
 
@@ -63,7 +61,7 @@ type NewPollerOptions[T any] struct {
 	Handler PollingHandler[T]
 
 	// Tracer contains the Tracer from the client that's creating the Poller.
-	Tracer tracing.Tracer
+	Tracer any
 }
 
 // NewPoller creates a Poller based on the provided initial response.
@@ -140,7 +138,7 @@ type NewPollerFromResumeTokenOptions[T any] struct {
 	Handler PollingHandler[T]
 
 	// Tracer contains the Tracer from the client that's creating the Poller.
-	Tracer tracing.Tracer
+	Tracer any
 }
 
 // NewPollerFromResumeToken creates a Poller from a resume token string.
@@ -212,7 +210,7 @@ type Poller[T any] struct {
 	resp   *http.Response
 	err    error
 	result *T
-	tracer tracing.Tracer
+	tracer any
 	done   bool
 }
 
@@ -237,9 +235,6 @@ func (p *Poller[T]) PollUntilDone(ctx context.Context,
 		cp.Frequency = 30 * time.Second
 	}
 
-	ctx, endSpan := StartSpan(ctx, fmt.Sprintf("%s.PollUntilDone", shortenTypeName(reflect.TypeOf(*p).Name())), p.tracer, nil)
-	defer func() { endSpan(err) }()
-
 	// skip the floor check when executing tests so they don't take so long
 	if isTest := flag.Lookup("test.v"); isTest == nil && cp.Frequency < time.Second {
 		err = errors.New("polling frequency minimum is one second")
@@ -299,9 +294,6 @@ func (p *Poller[T]) Poll(ctx context.Context) (resp *h
 		return
 	}
 
-	ctx, endSpan := StartSpan(ctx, fmt.Sprintf("%s.Poll", shortenTypeName(reflect.TypeOf(*p).Name())), p.tracer, nil)
-	defer func() { endSpan(err) }()
-
 	resp, err = p.op.Poll(ctx)
 	if err != nil {
 		return
@@ -334,9 +326,6 @@ func (p *Poller[T]) Result(ctx context.Context) (res T
 		res = *p.result
 		return
 	}
-
-	ctx, endSpan := StartSpan(ctx, fmt.Sprintf("%s.Result", shortenTypeName(reflect.TypeOf(*p).Name())), p.tracer, nil)
-	defer func() { endSpan(err) }()
 
 	err = p.op.Result(ctx, p.result)
 	var respErr *exported.ResponseError
