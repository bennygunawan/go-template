package server

import (
	"fmt"
	"strings"

	"github.com/bennygunawan/go-template/internal/app"
	"github.com/bennygunawan/go-template/internal/app/database"
	healthttp "github.com/bennygunawan/go-template/internal/health/delivery/http"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func RestCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "rest",
		Short: "running rest api",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			logrus.Info("Starting Rest-API")
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			ctr := app.NewContainer()
			//set database
			db := database.NewPostgresDatabase()
			ctr.SetDatabase(db)
			ctr.GetLogger().Info("Starting restapi")

			gin, _ := GetGINEngine(ctr.GetLogger(), app.GetEnv("app.env", "dev"), app.GetEnv("server.mode", "debug"))

			//register controller
			healthttp.NewHealthController(gin)

			app.RunServer(gin, app.GetEnv("server.host", "0.0.0.0"), app.GetEnv("server.port", "8080"), ctr.GetLogger())

			return err
		},
		PostRunE: func(cmd *cobra.Command, args []string) error {
			logrus.Info("Shutdown Rest-API")
			return nil
		},
	}
}

func GetGINEngine(logger *logrus.Entry, env string, mode string) (*gin.Engine, error) {

	var ginEngine *gin.Engine
	var err error

	// setup mode
	switch mode {
	case gin.ReleaseMode:
		gin.SetMode(mode)
	default:
		gin.SetMode(gin.DebugMode)
	}
	logger.Logger.Info(fmt.Sprintf("gin mode : %s", mode))

	// setup engine
	switch strings.ToLower(env) {
	case "prod", "prd", "dc1", "dc2":
		ginEngine = gin.New()
		ginEngine.Use(gin.Recovery())
	default:
		ginEngine = gin.Default()
	}
	logger.Logger.Info(fmt.Sprintf("gin env : %s", env))

	// setup cors
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AddAllowHeaders("Authorization", "LogReff", "ApprovalGUID", "UserNIK", "SpvNIK")
	ginEngine.Use(cors.New(corsConfig))

	// setup middleware
	ginEngine.RemoveExtraSlash = true
	ginEngine.RedirectTrailingSlash = true
	// ginEngine.Use()

	return ginEngine, err
}
