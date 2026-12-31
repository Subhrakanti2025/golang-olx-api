package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

var ErrorObjNotFound = errors.New("image key not found")

type StoreClient struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucketName    string
}

type StorageCfg struct {
	AccessKey    string
	AccessSecret string
	BucketName   string
	Region       string
	Endpoint     string
}

func StorageConfig(ctx context.Context, cfg StorageCfg) (*StoreClient, error) {
	// storCfg, err := config.LoadDefaultConfig(ctx,
	// 	config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyId, cfg.AccessKeySecret, "")),
	// 	config.WithRegion("auto"),
	// )

	storCfg, err := config.LoadDefaultConfig(ctx,
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				cfg.AccessKey,
				cfg.AccessSecret,
				"",
			),
		),
		config.WithRegion(cfg.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("Storage failed to load %d", err)
	}

	// client := s3.NewFromConfig(storCfg, func(o *s3.Options) {
	// 	o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountId))
	// })

	client := s3.NewFromConfig(storCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
	})

	presignClient := s3.NewPresignClient(client)
	storageInfo := StoreClient{
		client:        client,
		presignClient: presignClient,
		bucketName:    cfg.BucketName,
	}
	return &storageInfo, nil
}

func (c *StoreClient) GeneratorPreSignUrl(context context.Context, cfg StoreClient, key string, contentType string, expiryTime time.Duration, contentLength int64) (string, error) {
	presignResult, err := c.presignClient.PresignPutObject(context, &s3.PutObjectInput{
		Bucket:        aws.String(cfg.bucketName),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(contentLength),
	}, s3.WithPresignExpires(expiryTime))

	if err != nil {
		log.Fatal("Could not process image")
	}

	return presignResult.URL, nil
}

func (c *StoreClient) Head(ctx context.Context, key string) (*s3.HeadObjectOutput, error) {
	result, err := c.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(c.bucketName),
		Key:    aws.String(key),
	})

	if err != nil {
		if isNotFound(err) {
			return nil, ErrorObjNotFound
		}
		return nil, fmt.Errorf("error: %w", err)
	}

	return result, nil
}

func (c *StoreClient) GetImage(ctx context.Context, key string) ([]byte, error) {
	result, err := c.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucketName),
		Key:    aws.String(key),
	})

	if err != nil {
		if isNotFound(err) {
			return nil, ErrorObjNotFound
		}
		return nil, fmt.Errorf("failed to get object: %w", err)
	}

	defer result.Body.Close()

	imageData, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read image: %w", err)
	}

	return imageData, nil
}

func (c *StoreClient) PutImage(
	ctx context.Context,
	key string,
	body io.Reader,
) error {
	_, err := c.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(c.bucketName),
		Key:    aws.String(key),
		Body:   body,
	})

	if err != nil {
		return fmt.Errorf("failed to put image %q: %w", key, err)
	}

	return nil
}
func isNotFound(err error) bool {
	var apiError smithy.APIError
	if errors.As(err, &apiError) {
		switch apiError.ErrorCode() {
		case "NotFound", "NoSuchKey":
			return true
		}
	}
	return false
}
