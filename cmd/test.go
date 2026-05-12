package cmd

import (
	"github.com/bennygunawan/go-template/internal/app"
	"github.com/bennygunawan/go-template/internal/app/database"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

func testCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "test",
		Short: "running rest api",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			// logrus.Info("Starting Rest-API")
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			ctr := app.NewContainer()
			//set database
			db := database.NewPostgresDatabase()
			ctr.SetDatabase(db)

			var arg string
			if len(args) > 0 {
				arg = args[0]
			}
			ctr.GetLogger().WithField("args", logrus.Fields{"args": args}).Info(arg)

			switch arg {
			case "1":
				ctr.GetLogger().Info("coba lagi")
			default:
				logMsg := "logging example"
				ctr.GetLogger().WithField("zdata", 123).Info(logMsg)
				ctr.GetLogger().WithFields(logrus.Fields{"zdata": "1"}).Info(logMsg)
				ctr.GetLogger().WithFields(logrus.Fields{"zdata": []string{"apple", "banana", "orange"}}).Info(logMsg)
				ctr.GetLogger().WithField("zmetadata", logrus.Fields{"zdata": "1"}).Info(logMsg)
			}

			return err
		},
		PostRunE: func(cmd *cobra.Command, args []string) error {
			// logrus.Info("Shutdown Rest-API")
			return nil
		},
	}
}
