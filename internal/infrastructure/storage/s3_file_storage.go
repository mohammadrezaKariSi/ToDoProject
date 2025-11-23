package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
)

// S3FileStorage implements FileStorage using AWS S3
type S3FileStorage struct {
	client *s3.S3
	bucket string
}

// NewS3FileStorage creates a new S3FileStorage
func NewS3FileStorage(client *s3.S3, bucket string) *S3FileStorage {
	return &S3FileStorage{
		client: client,
		bucket: bucket,
	}
}

// Upload uploads a file to S3
func (s *S3FileStorage) Upload(ctx context.Context, fileID string, reader io.Reader, contentType string, size int64) error {
	_, err := s.client.PutObjectWithContext(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(fileID),
		Body:          aws.ReadSeekCloser(reader),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	})

	if err != nil {
		return fmt.Errorf("failed to upload to S3: %w", err)
	}

	return nil
}

// Download downloads a file from S3
func (s *S3FileStorage) Download(ctx context.Context, fileID string) (io.ReadCloser, error) {
	result, err := s.client.GetObjectWithContext(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fileID),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to download from S3: %w", err)
	}

	return result.Body, nil
}

// Delete deletes a file from S3
func (s *S3FileStorage) Delete(ctx context.Context, fileID string) error {
	_, err := s.client.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fileID),
	})

	if err != nil {
		return fmt.Errorf("failed to delete from S3: %w", err)
	}

	return nil
}

