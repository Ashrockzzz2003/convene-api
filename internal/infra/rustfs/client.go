package rustfs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/IAmRiteshKoushik/convene-platform/internal/logger"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Client owns the configured RustFS S3 client and its HTTP transport.
type Client struct {
	Bucket string

	httpClient *http.Client
	presign    *s3.PresignClient
	s3         *s3.Client
	expiresIn  time.Duration
}

// PresignedPut describes the request a caller must make to upload one object.
type PresignedPut struct {
	ExpiresAt time.Time
	Headers   http.Header
	Method    string
	URL       string
}

// PresignedGet describes a time-limited URL for downloading one object.
type PresignedGet struct {
	ExpiresAt time.Time
	Method    string
	URL       string
}

func New(ctx context.Context, cfg Config, log *logger.Logger) (*Client, error) {
	if !cfg.Enabled {
		log.Info(ctx, "RustFS not enabled")
		return nil, nil
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	httpClient := &http.Client{Timeout: time.Duration(cfg.RequestTimeoutSeconds) * time.Second}
	awsCfg := aws.Config{
		Region:                        cfg.Region,
		Credentials:                   aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")),
		HTTPClient:                    httpClient,
		// Neon / S3-compatible presigned PUTs reject empty-body checksums that
		// newer AWS SDKs embed by default.
		RequestChecksumCalculation:    aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation:    aws.ResponseChecksumValidationWhenRequired,
	}
	s3Client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(cfg.Endpoint)
		options.UsePathStyle = true
	})
	client := &Client{
		Bucket:     cfg.Bucket,
		httpClient: httpClient,
		presign:    s3.NewPresignClient(s3Client),
		s3:         s3Client,
		expiresIn:  time.Duration(cfg.PresignExpirySeconds) * time.Second,
	}
	if err := client.ensureBucket(ctx); err != nil {
		return nil, fmt.Errorf("initialize RustFS bucket %q: %w", cfg.Bucket, err)
	}

	log.Info(ctx, "RustFS activated", logger.String("bucket", cfg.Bucket))
	return client, nil
}

// Ping confirms that the configured bucket is reachable through the S3 API.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.s3.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(c.Bucket)})
	if err != nil {
		return fmt.Errorf("head RustFS bucket %q: %w", c.Bucket, err)
	}
	return nil
}

// PresignPut creates a time-limited path-style URL for uploading one object.
func (c *Client) PresignPut(ctx context.Context, objectKey, contentType string) (PresignedPut, error) {
	request, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.Bucket),
		Key:         aws.String(objectKey),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(c.expiresIn))
	if err != nil {
		return PresignedPut{}, fmt.Errorf("presign RustFS PUT for %q: %w", objectKey, err)
	}

	return PresignedPut{
		ExpiresAt: time.Now().Add(c.expiresIn),
		Headers:   request.SignedHeader.Clone(),
		Method:    request.Method,
		URL:       request.URL,
	}, nil
}

// PresignGet creates a time-limited path-style URL for downloading one object.
func (c *Client) PresignGet(ctx context.Context, objectKey string) (PresignedGet, error) {
	request, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.Bucket),
		Key:    aws.String(objectKey),
	}, s3.WithPresignExpires(c.expiresIn))
	if err != nil {
		return PresignedGet{}, fmt.Errorf("presign RustFS GET for %q: %w", objectKey, err)
	}

	return PresignedGet{
		ExpiresAt: time.Now().Add(c.expiresIn),
		Method:    request.Method,
		URL:       request.URL,
	}, nil
}

// ObjectHead is metadata returned by HeadObject.
type ObjectHead struct {
	ContentType   string
	ContentLength int64
	Exists        bool
}

// HeadObject checks whether an object exists and returns size/content-type.
func (c *Client) HeadObject(ctx context.Context, objectKey string) (ObjectHead, error) {
	out, err := c.s3.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(c.Bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return ObjectHead{}, fmt.Errorf("head RustFS object %q: %w", objectKey, err)
	}
	head := ObjectHead{Exists: true}
	if out.ContentType != nil {
		head.ContentType = *out.ContentType
	}
	if out.ContentLength != nil {
		head.ContentLength = *out.ContentLength
	}
	return head, nil
}

// UploadWithPresignedPut uploads body using a freshly-created pre-signed URL.
func (c *Client) UploadWithPresignedPut(ctx context.Context, objectKey, contentType string, body io.Reader) (PresignedPut, error) {
	request, err := c.PresignPut(ctx, objectKey, contentType)
	if err != nil {
		return PresignedPut{}, err
	}

	httpRequest, err := http.NewRequestWithContext(ctx, request.Method, request.URL, body)
	if err != nil {
		return PresignedPut{}, fmt.Errorf("build RustFS pre-signed PUT request: %w", err)
	}
	httpRequest.Header = request.Headers.Clone()
	response, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return PresignedPut{}, fmt.Errorf("send RustFS pre-signed PUT request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return PresignedPut{}, fmt.Errorf("RustFS pre-signed PUT for %q returned %s", objectKey, response.Status)
	}
	return request, nil
}

func (c *Client) Shutdown() error {
	return nil
}

func (c *Client) ensureBucket(ctx context.Context) error {
	_, err := c.s3.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(c.Bucket)})
	if err == nil {
		return nil
	}
	if _, createErr := c.s3.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(c.Bucket)}); createErr != nil {
		return fmt.Errorf("create bucket after head failed: %w", createErr)
	}
	return nil
}
