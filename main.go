package main

import (
	"context"
	"fmt"
	"log"

	"github.com/akramfirmansyah/aws-s3/database"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	resp, err := database.GetS3Client().ListObjectsV2(context.TODO(), &s3.ListObjectsV2Input{
		Bucket: aws.String(database.GetS3Bucket()),
	})

	if err != nil {
		log.Fatalf("failed to list objects: %v", err)
	}

	fmt.Println("Daftar file di bucket:")
	for _, item := range resp.Contents {
		fmt.Printf("- %s (%.2f KB)\n", *item.Key, float64(*item.Size)/1024)
	}

}
