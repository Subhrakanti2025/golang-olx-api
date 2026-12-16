package storage

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type StoreClient struct {
	client        *s3.Client
	presignClient *s3.PresignClient
}

type StorageCfg struct {
	AccessKeyId     string
	AccessKeySecret string
	AccountId       string
	BucketName      string
}

func StorageConfig(ctx context.Context, cfg StorageCfg) (*StoreClient, error) {
	strCfg, err := config.LoadDefaultConfig(ctx,
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyId, cfg.AccessKeySecret, "")),
		config.WithRegion("auto"),
	)
	if err != nil {
		return nil, fmt.Errorf("Storage failed to load %d", err)
	}

	client := s3.NewFromConfig(strCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountId))
	})
	presignClient := s3.NewPresignClient(client)
	storageInfo := StoreClient{
		client:        client,
		presignClient: presignClient,
	}
	return &storageInfo, nil
}

func (c *StoreClient) StoreClient(context context.Context, cfg StorageCfg, key string, contentType string, expiryTime time.Duration, contentLength int64) {
	presignResult, err := c.presignClient.PresignPutObject(context, &s3.PutObjectInput{
		Bucket:        aws.String(cfg.BucketName),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(contentLength),
	}, s3.WithPresignExpires(expiryTime))

	if err != nil {
		log.Fatal("Could not process image")
	}

	return presignResult.URL, nil
}
