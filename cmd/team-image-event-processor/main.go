package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/google/uuid"

	"github.com/densestvoid/the-amazing-race-score-tracker/data/image"
	"github.com/densestvoid/the-amazing-race-score-tracker/utils"
)

var (
	DBAddr        = utils.MustLookupEnv("DB_ADDR")
	DBPort        = utils.MustLookupEnv("DB_PORT")
	DBUser        = utils.MustLookupEnv("DB_USER")
	DBPassword    = utils.MustLookupEnv("DB_PASSWORD")
	DB            = utils.MustConnectToDB(DBAddr, DBPort, DBUser, DBPassword)
	TeamImageRepo = image.NewSQLRepository(DB)
)

func main() {
	lambda.Start(Handle)
}

func Handle(ctx context.Context, event events.S3Event) error {
	for _, record := range event.Records {
		teamID, err := uuid.Parse(record.S3.Object.URLDecodedKey)
		if err != nil {
			return err
		}

		switch record.EventName {
		case "s3:ObjectCreated:Put":
			TeamImageRepo.Store(ctx, teamID, record.S3.Object.Key)
		case "s3:ObjectDeleted:Delete":
			TeamImageRepo.Delete(ctx, teamID)
		default:
			return fmt.Errorf("unsupported event type: %s", record.EventName)
		}
	}

	return nil
}
