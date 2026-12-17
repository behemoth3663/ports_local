--- vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/pager.go.orig	2026-12-17 20:18:53 UTC
+++ vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/pager.go
@@ -7,12 +7,9 @@ import (
 	"context"
 	"encoding/json"
 	"errors"
-	"fmt"
 	"net/http"
-	"reflect"
 
 	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
-	"github.com/Azure/azure-sdk-for-go/sdk/azcore/tracing"
 )
 
 // PagingHandler contains the required data for constructing a Pager.
@@ -25,7 +22,7 @@ type PagingHandler[T any] struct {
 	Fetcher func(context.Context, *T) (T, error)
 
 	// Tracer contains the Tracer from the client that's creating the Pager.
-	Tracer tracing.Tracer
+	Tracer any
 }
 
 // Pager provides operations for iterating over paged responses.
@@ -33,7 +30,7 @@ type Pager[T any] struct {
 type Pager[T any] struct {
 	current   *T
 	handler   PagingHandler[T]
-	tracer    tracing.Tracer
+	tracer    any
 	firstPage bool
 	// fetchErr is set when Fetcher returns an error, placing the Pager in a
 	// terminal state so that More returns false.
@@ -91,10 +88,6 @@ func (p *Pager[T]) NextPage(ctx context.Context) (T, e
 		// non-LRO case, first page
 		p.firstPage = false
 	}
-
-	var err error
-	ctx, endSpan := StartSpan(ctx, fmt.Sprintf("%s.NextPage", shortenTypeName(reflect.TypeOf(*p).Name())), p.tracer, nil)
-	defer func() { endSpan(err) }()
 
 	resp, err := p.handler.Fetcher(ctx, p.current)
 	if err != nil {
