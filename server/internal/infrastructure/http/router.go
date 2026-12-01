package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	authApp "github.com/toby-minigames/server/internal/modules/auth/application"
	authHandler "github.com/toby-minigames/server/internal/modules/auth/handler"
	economyApp "github.com/toby-minigames/server/internal/modules/economy/application"
	economyHandler "github.com/toby-minigames/server/internal/modules/economy/handler"
	economyInfra "github.com/toby-minigames/server/internal/modules/economy/infrastructure"
	gamesApp "github.com/toby-minigames/server/internal/modules/games/application"
	gamesHandler "github.com/toby-minigames/server/internal/modules/games/handler"
	gamesInfra "github.com/toby-minigames/server/internal/modules/games/infrastructure"
	rankingsApp "github.com/toby-minigames/server/internal/modules/rankings/application"
	rankingsHandler "github.com/toby-minigames/server/internal/modules/rankings/handler"
	rankingsInfra "github.com/toby-minigames/server/internal/modules/rankings/infrastructure"
	reportsApp "github.com/toby-minigames/server/internal/modules/reports/application"
	reportsHandler "github.com/toby-minigames/server/internal/modules/reports/handler"
	reportsInfra "github.com/toby-minigames/server/internal/modules/reports/infrastructure"
	reviewsApp "github.com/toby-minigames/server/internal/modules/reviews/application"
	reviewsHandler "github.com/toby-minigames/server/internal/modules/reviews/handler"
	reviewsInfra "github.com/toby-minigames/server/internal/modules/reviews/infrastructure"
	scoresApp "github.com/toby-minigames/server/internal/modules/scores/application"
	scoresHandler "github.com/toby-minigames/server/internal/modules/scores/handler"
	scoresInfra "github.com/toby-minigames/server/internal/modules/scores/infrastructure"
	usersApp "github.com/toby-minigames/server/internal/modules/users/application"
	usersHandler "github.com/toby-minigames/server/internal/modules/users/handler"
	usersInfra "github.com/toby-minigames/server/internal/modules/users/infrastructure"
	"github.com/toby-minigames/server/internal/shared/database"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/middleware"
	"github.com/toby-minigames/server/internal/shared/response"
	"github.com/toby-minigames/server/internal/shared/security"
	"github.com/toby-minigames/server/internal/shared/storage"
	"gorm.io/gorm"
)

// NewRouter construye y configura el motor HTTP Gin sin almacenamiento de archivos externo.
func NewRouter(db *gorm.DB, jwtMgr *security.JWTManager, environment string) *gin.Engine {
	return NewRouterWithStorage(db, jwtMgr, environment, nil, "")
}

// NewRouterWithStorage construye el motor HTTP Gin inyectando el servicio de almacenamiento BlobStorage.
func NewRouterWithStorage(db *gorm.DB, jwtMgr *security.JWTManager, environment string, blobStorage storage.BlobStorage, localUploadDir string) *gin.Engine {
	if environment != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.CORS())
	if localUploadDir != "" {
		router.Static("/uploads", localUploadDir)
	}

	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := database.Ping(ctx, db); err != nil {
			response.Error(c, appErrors.Internal("database healthcheck failed"))
			return
		}
		response.Success(c, http.StatusOK, gin.H{"status": "ok"}, "Service is healthy")
	})

	playerRepo := usersInfra.NewPostgresPlayerRepository(db)
	profileRepo := usersInfra.NewPostgresGameProfileRepository(db)
	gameRepo := gamesInfra.NewPostgresGameRepository(db)
	categoryRepo := gamesInfra.NewPostgresCategoryRepository(db)
	matchRepo := scoresInfra.NewPostgresMatchHistoryRepository(db)
	rankingRepo := rankingsInfra.NewPostgresRankingRepository(db)
	itemRepo := economyInfra.NewPostgresItemRepository(db)
	inventoryRepo := economyInfra.NewPostgresInventoryRepository(db)
	reviewRepo := reviewsInfra.NewPostgresReviewRepository(db)
	reportRepo := reportsInfra.NewPostgresReportRepository(db)

	authSvc := authApp.NewAuthService(playerRepo, jwtMgr)
	userSvc := usersApp.NewUserService(playerRepo, profileRepo, gameRepo)
	gameSvc := gamesApp.NewGameService(gameRepo, categoryRepo)
	scoreSvc := scoresApp.NewScoreService(matchRepo, gameRepo)
	rankingSvc := rankingsApp.NewRankingService(rankingRepo, gameRepo)
	economySvc := economyApp.NewEconomyService(itemRepo, inventoryRepo)
	reviewSvc := reviewsApp.NewReviewService(reviewRepo, gameRepo)
	reportSvc := reportsApp.NewReportService(reportRepo, gameRepo)

	authMW := middleware.AuthRequired(jwtMgr)
	playerOnlyMW := middleware.PlayerOnly()
	modOrAdminMW := middleware.ModeratorOrAdmin()
	adminOnlyMW := middleware.AdminOnly()

	v1 := router.Group("/api/v1")
	authHandler.NewAuthHandler(authSvc).RegisterRoutes(v1)
	uh := usersHandler.NewUserHandler(userSvc)
	uh.RegisterRoutes(v1, authMW, playerOnlyMW)
	uh.RegisterAdminRoutes(v1, authMW, adminOnlyMW)
	if blobStorage != nil {
		avatarSvc := usersApp.NewAvatarService(playerRepo, blobStorage)
		usersHandler.NewAvatarHandler(avatarSvc).RegisterRoutes(v1, authMW, playerOnlyMW)
	}

	gh := gamesHandler.NewGameHandler(gameSvc)
	gh.RegisterRoutes(v1)
	gh.RegisterAdminRoutes(v1, authMW, adminOnlyMW)
	if blobStorage != nil {
		gameAssetsSvc := gamesApp.NewGameAssetsService(gameRepo, blobStorage)
		gamesHandler.NewGameAssetsHandler(gameAssetsSvc).RegisterAdminRoutes(v1, authMW, adminOnlyMW)
	}

	scoresHandler.NewScoreHandler(scoreSvc).RegisterRoutes(v1, authMW, playerOnlyMW)
	rankingsHandler.NewRankingHandler(rankingSvc).RegisterRoutes(v1)
	economyHandler.NewEconomyHandler(economySvc).RegisterRoutes(v1, authMW, playerOnlyMW)

	rvh := reviewsHandler.NewReviewHandler(reviewSvc)
	rvh.RegisterRoutes(v1, authMW, playerOnlyMW)
	rvh.RegisterAdminRoutes(v1, authMW, modOrAdminMW)

	rph := reportsHandler.NewReportHandler(reportSvc)
	rph.RegisterRoutes(v1, authMW, playerOnlyMW)
	rph.RegisterAdminRoutes(v1, authMW, modOrAdminMW)

	return router
}
