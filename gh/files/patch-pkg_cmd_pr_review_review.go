--- pkg/cmd/pr/review/review.go.orig	2026-12-10 17:45:27 UTC
+++ pkg/cmd/pr/review/review.go
@@ -35,7 +35,6 @@ type ReviewOptions struct {
 
 	BodyDir     string
 	AttachFlag  *attachments.Flag
-	AttachEvent *attachments.TelemetryEvent
 	Assets      []attachments.UserAsset
 }
 
@@ -157,7 +156,6 @@ func NewCmdReview(f *cmdutil.Factory, telemetry ghtele
 			}
 
 			var err error
-			opts.AttachEvent = attachments.BeginTelemetry(telemetry, cmd.CommandPath(), opts.AttachFlag.Count())
 			opts.Assets, err = opts.AttachFlag.UserAssets()
 			if err != nil {
 				return err
@@ -238,7 +236,6 @@ func reviewRun(opts *ReviewOptions) error {
 		var body string
 		var uploadResult attachments.UploadResult
 		body, uploadResult, uploadErr = uploader.UploadAndAttach(context.Background(), reviewData.Body, opts.BodyDir, opts.Assets)
-		opts.AttachEvent.RecordOperations(uploadResult)
 		if uploadErr != nil && uploadResult.Uploaded == 0 {
 			return fmt.Errorf("%w\nno review was submitted", uploadErr)
 		}
