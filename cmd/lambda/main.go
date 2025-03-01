package main

import (
	"context"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"

	tar "github.com/densestvoid/the-amazing-race-score-tracker"
	playerData "github.com/densestvoid/the-amazing-race-score-tracker/data/player"
	seasonData "github.com/densestvoid/the-amazing-race-score-tracker/data/season"
	sessionData "github.com/densestvoid/the-amazing-race-score-tracker/data/session"
	userData "github.com/densestvoid/the-amazing-race-score-tracker/data/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/rest"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/deleter"
	imageService "github.com/densestvoid/the-amazing-race-score-tracker/services/image"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/player"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/season"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/session"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/user"
	"github.com/densestvoid/the-amazing-race-score-tracker/services/validation"
	"github.com/densestvoid/the-amazing-race-score-tracker/utils"
)

var (
	S3BucketName = utils.MustLookupEnv("S3_BUCKET_NAME")

	DBAddr     = utils.MustLookupEnv("DB_ADDR")
	DBPort     = utils.MustLookupEnv("DB_PORT")
	DBUser     = utils.MustLookupEnv("DB_USER")
	DBPassword = utils.MustLookupEnv("DB_PASSWORD")
	DB         = utils.MustConnectToDB(DBAddr, DBPort, DBUser, DBPassword)

	playerRepo       = playerData.NewSQLRepository(DB)
	playerManager    = player.NewManager(playerRepo)
	playerMiddleware = rest.NewPlayerMiddleware(playerRepo)

	userRepo    = userData.NewSQLRepository(DB)
	userManager = user.NewManager(userRepo, playerRepo, &validation.EmailValidator{}, &validation.PasswordValidator{})

	seasonRepo = seasonData.NewRepository(DB)

	sessionRepo       = sessionData.NewSQLRepository(DB)
	sessionManager    = session.NewManager(sessionRepo, userRepo)
	sessionMiddleware = rest.NewSessionMiddleware(sessionManager, userManager)

	seasonManager  = season.NewManager(seasonRepo)
	deleterService = deleter.NewDeleter(
		userManager,
		playerManager,
		sessionManager,
		seasonManager,
	)
)

func Handle(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	awsCfg, err := awsConfig.LoadDefaultConfig(ctx)
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}

	s3Client := s3.NewFromConfig(awsCfg)
	s3PresignClient := s3.NewPresignClient(s3Client)
	s3Provider := imageService.NewS3Provider(S3BucketName, s3PresignClient, time.Minute)

	mux := chi.NewMux()

	// No home screen yet, route to seasons list
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/seasons", http.StatusSeeOther)
	})

	// Handlers for /assets
	mux.Handle("/assets/*", middleware.SetHeader("Cache-Control", "max-age=86400")(
		http.FileServer(http.FS(tar.AssetFiles)),
	))

	// Handlers for favicons
	mux.Handle("/*", middleware.SetHeader("Cache-Control", "max-age=86400")(
		http.FileServer(http.FS(tar.FaviconFile)),
	))

	// Handler for `/auth``
	authEndpoints := rest.NewAuthEndpoints(sessionMiddleware, userManager, sessionManager)
	mux.Route("/auth", authEndpoints.NewMux())

	// Handlers for `/users`
	userEndpoints := rest.NewUserEndpoints(sessionMiddleware, userManager, playerManager, deleterService)
	mux.Route("/users", userEndpoints.NewMux())

	// Handlers for `/players`
	playerEndpoints := rest.NewPlayerEndpoints(sessionMiddleware, playerMiddleware, playerManager)
	mux.Route("/player", playerEndpoints.NewMux())

	// Handlers for `/seasons`
	mux.Route("/seasons", rest.NewSeasonMux(sessionManager, seasonRepo, userManager, playerRepo))

	// Handler for `/components`
	componentsEndpoints := rest.NewComponentEndpoints(sessionManager, userManager, playerRepo)
	mux.Route("/components", componentsEndpoints.NewMux())

	// Handlers for `/team-image`
	teamImageEndpoints := rest.NewTeamImageEndpoints(s3Provider, seasonRepo)
	mux.Route("/team-image", teamImageEndpoints.NewMux())

	loggedMux := middleware.Logger(mux)

	return httpadapter.New(loggedMux).ProxyWithContext(ctx, event)
}

func main() {
	lambda.Start(Handle)
}
