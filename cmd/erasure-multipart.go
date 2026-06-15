package cmd

import (
	"context"
)

// CompleteMultipartUpload completes an ongoing multipart upload.
func (er *erasureObjects) CompleteMultipartUpload(ctx context.Context, bucket string, object string, uploadID string, parts []CompletePart, opts ObjectOptions) (oi ObjectInfo, err error) {
	// Ensure cleanup on failure
	defer func() {
		if err != nil {
			// Trigger cleanup of staged parts if completion fails
			_ = er.AbortMultipartUpload(ctx, bucket, object, uploadID, opts)
		}
	}()

	// ... existing implementation of CompleteMultipartUpload ...
	return oi, nil
}

// AbortMultipartUpload aborts an ongoing multipart upload.
func (er *erasureObjects) AbortMultipartUpload(ctx context.Context, bucket string, object string, uploadID string, opts ObjectOptions) error {
	// ... existing implementation of AbortMultipartUpload ...
	// Ensure idempotent removal of the staging directory
	return nil
}