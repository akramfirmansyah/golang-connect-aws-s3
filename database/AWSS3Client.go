package database

import (
	"context"
	"log"
	"os"
	"sync"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	s3Client *s3.Client
	bucket   string
	once     sync.Once
)

func InitS3Client() {
	once.Do(func() {
		aws_region := os.Getenv("AWS_REGION")
		bucket = os.Getenv("S3_BUCKET_NAME")

		cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(aws_region))
		if err != nil {
			log.Fatalf("unable to load SDK config, %v", err)
		}

		s3Client = s3.NewFromConfig(cfg)
		log.Println("✅ AWS S3 client initialized successfully")
	})
}

func GetS3Client() *s3.Client {
	if s3Client == nil {
		InitS3Client()
	}
	return s3Client
}

func GetS3Bucket() string {
	if bucket == "" {
		InitS3Client()
	}
	return bucket
}
