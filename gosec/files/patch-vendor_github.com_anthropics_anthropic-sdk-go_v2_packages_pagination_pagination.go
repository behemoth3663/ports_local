--- vendor/github.com/anthropics/anthropic-sdk-go/v2/packages/pagination/pagination.go.orig	2026-12-18 18:41:10 UTC
+++ vendor/github.com/anthropics/anthropic-sdk-go/v2/packages/pagination/pagination.go
@@ -69,7 +69,6 @@ func (r *Page[T]) GetNextPage() (res *Page[T], err err
 	}
 	var raw *http.Response
 	cfg.ResponseInto = &raw
-	cfg.SetResponseBodyInto(&res)
 	err = cfg.Execute()
 	if err != nil {
 		return nil, err
@@ -189,7 +188,6 @@ func (r *TokenPage[T]) GetNextPage() (res *TokenPage[T
 	}
 	var raw *http.Response
 	cfg.ResponseInto = &raw
-	cfg.SetResponseBodyInto(&res)
 	err = cfg.Execute()
 	if err != nil {
 		return nil, err
@@ -291,7 +289,6 @@ func (r *PageCursor[T]) GetNextPage() (res *PageCursor
 	}
 	var raw *http.Response
 	cfg.ResponseInto = &raw
-	cfg.SetResponseBodyInto(&res)
 	err = cfg.Execute()
 	if err != nil {
 		return nil, err
@@ -405,7 +402,6 @@ func (r *BidirectionalPageCursor[T]) GetNextPage() (re
 	}
 	var raw *http.Response
 	cfg.ResponseInto = &raw
-	cfg.SetResponseBodyInto(&res)
 	err = cfg.Execute()
 	if err != nil {
 		return nil, err
@@ -523,7 +519,6 @@ func (r *ReportPageCursor[T]) GetNextPage() (res *Repo
 	}
 	var raw *http.Response
 	cfg.ResponseInto = &raw
-	cfg.SetResponseBodyInto(&res)
 	err = cfg.Execute()
 	if err != nil {
 		return nil, err
