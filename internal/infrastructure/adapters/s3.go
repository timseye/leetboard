package adapters

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type S3Adapter struct {
	baseDir string
}

func NewS3Adapter(baseDir string) *S3Adapter {
	return &S3Adapter{baseDir: baseDir}
}

func (s *S3Adapter) CreateBucket(bucket string) error {
	bucketPath := filepath.Join(s.baseDir, bucket)
	if _, err := os.Stat(bucketPath); err == nil {
		// idempotent
		return nil
	}
	return os.MkdirAll(bucketPath, 0o755)
}

func (s *S3Adapter) UploadObject(bucket, key string, content []byte) (string, error) {
	bucketPath := filepath.Join(s.baseDir, bucket)
	if _, err := os.Stat(bucketPath); os.IsNotExist(err) {
		return "", fmt.Errorf("bucket does not exist")
	}

	// Add timestamp prefix to reduce collision risk
	if !strings.Contains(key, "__") {
		key = fmt.Sprintf("%d__%s", time.Now().UnixNano(), key)
	}
	objectPath := filepath.Join(bucketPath, key)
	if err := os.WriteFile(objectPath, content, 0o644); err != nil {
		return "", err
	}

	// Update objects.csv
	objectsCSVPath := filepath.Join(bucketPath, "objects.csv")
	file, err := os.OpenFile(objectsCSVPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	timestamp := time.Now().Format(time.RFC3339)
	writer.Write([]string{key, timestamp})
	writer.Flush()

	// Return the path or URL
	return fmt.Sprintf("/storage/%s/%s", bucket, key), nil
}

func (s *S3Adapter) GetObject(bucket, key string) ([]byte, error) {
	objectPath := filepath.Join(s.baseDir, bucket, key)
	return os.ReadFile(objectPath)
}

func (s *S3Adapter) DeleteObject(bucket, key string) error {
	objectPath := filepath.Join(s.baseDir, bucket, key)
	if err := os.Remove(objectPath); err != nil {
		return err
	}

	// Update CSV
	objectsCSVPath := filepath.Join(s.baseDir, bucket, "objects.csv")
	oldData, err := os.ReadFile(objectsCSVPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(oldData), "\n")
	newLines := []string{}
	for _, line := range lines {
		if !strings.HasPrefix(line, key+",") {
			newLines = append(newLines, line)
		}
	}
	return os.WriteFile(objectsCSVPath, []byte(strings.Join(newLines, "\n")), 0o644)
}

func (s *S3Adapter) GetObjectURL(bucket, key string) string {
	return fmt.Sprintf("/storage/%s/%s", bucket, key)
}
