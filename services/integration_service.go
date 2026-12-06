package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"go-microservice/models"
)

// IntegrationService manages S3-compatible object storage operations via MinIO.
type IntegrationService struct {
	client *minio.Client
	bucket string
}

// NewIntegrationService initializes a MinIO client from environment variables.
func NewIntegrationService() (*IntegrationService, error) {
	endpoint := getEnvOrDefault("MINIO_ENDPOINT", "minio:9000")
	accessKey := getEnvOrDefault("MINIO_ACCESS_KEY", "minioadmin")
	secretKey := getEnvOrDefault("MINIO_SECRET_KEY", "minioadmin")
	bucket := getEnvOrDefault("MINIO_BUCKET", "users-backups")
	useSSL := strings.EqualFold(os.Getenv("MINIO_USE_SSL"), "true")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("init minio client: %w", err)
	}

	return &IntegrationService{
		client: client,
		bucket: bucket,
	}, nil
}

// EnsureBucket creates the target bucket if it does not already exist.
func (s *IntegrationService) EnsureBucket(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("check bucket existence: %w", err)
	}
	if !exists {
		if err := s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("create bucket: %w", err)
		}
	}
	return nil
}

// ExportUsers serializes the user list as JSON and uploads it to MinIO.
func (s *IntegrationService) ExportUsers(ctx context.Context, users []models.User) (string, error) {
	if err := s.EnsureBucket(ctx); err != nil {
		return "", err
	}

	payload, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal users: %w", err)
	}

	objectName := fmt.Sprintf("users-export-%s.json", time.Now().UTC().Format("20060102T150405Z"))
	reader := bytes.NewReader(payload)

	_, err = s.client.PutObject(ctx, s.bucket, objectName, reader, int64(len(payload)), minio.PutObjectOptions{
		ContentType: "application/json",
	})
	if err != nil {
		return "", fmt.Errorf("upload object to minio: %w", err)
	}

	return objectName, nil
}

// ListExports returns the keys of all exported snapshots stored in the bucket.
func (s *IntegrationService) ListExports(ctx context.Context) ([]string, error) {
	if err := s.EnsureBucket(ctx); err != nil {
		return nil, err
	}

	var objects []string
	for obj := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Recursive: true}) {
		if obj.Err != nil {
			return nil, fmt.Errorf("list objects: %w", obj.Err)
		}
		objects = append(objects, obj.Key)
	}
	return objects, nil
}

// HealthCheck verifies connectivity to the MinIO server.
func (s *IntegrationService) HealthCheck(ctx context.Context) error {
	_, err := s.client.BucketExists(ctx, s.bucket)
	return err
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
