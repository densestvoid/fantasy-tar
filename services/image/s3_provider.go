package image

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	imageData "github.com/densestvoid/the-amazing-race-score-tracker/data/image"
)

type S3Provider struct {
	bucket     string
	client     *s3.PresignClient
	expiration time.Duration
}

func NewS3Provider(bucket string, client *s3.PresignClient, expiration time.Duration) *S3Provider {
	return &S3Provider{bucket: bucket, client: client, expiration: expiration}
}

func (s *S3Provider) presignedToHTTP(req *v4.PresignedHTTPRequest) (*http.Request, error) {
	reqURL, err := url.Parse(req.URL)
	if err != nil {
		return nil, err
	}

	return &http.Request{
		Method: req.Method,
		URL:    reqURL,
		Header: req.SignedHeader,
	}, nil
}

func (s *S3Provider) WriteURL(ctx context.Context, key fmt.Stringer) (*http.Request, error) {
	req, err := s.client.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.bucket,
		Key:    aws.String(key.String()),
	}, s3.WithPresignExpires(s.expiration))
	if err != nil {
		return nil, err
	}
	return s.presignedToHTTP(req)
}

func (s *S3Provider) ReadURL(ctx context.Context, key fmt.Stringer) (*http.Request, error) {
	req, err := s.client.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    aws.String(key.String()),
	}, s3.WithPresignExpires(s.expiration))
	if err != nil {
		return nil, imageData.ErrDoesNotExist
	}
	return s.presignedToHTTP(req)
}

func (s *S3Provider) DeleteURL(ctx context.Context, key fmt.Stringer) (*http.Request, error) {
	req, err := s.client.PresignDeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    aws.String(key.String()),
	}, s3.WithPresignExpires(s.expiration))
	if err != nil {
		return nil, err
	}
	return s.presignedToHTTP(req)
}
