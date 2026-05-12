package cmd

import (
	"fmt"

	"github.com/bennygunawan/go-template/cmd/server"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

const (
	AppName = "Appsss"
	Version = "0.0.1"
)

var (
	root = &cobra.Command{
		Use:     AppName,
		Version: Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			logrus.SetFormatter(&logrus.JSONFormatter{})
			logrus.Info(fmt.Sprintf("Starting Up App %s with verision %s", AppName, Version))
			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			logrus.Info(fmt.Sprintf("Shutting Down App %s with verision %s", AppName, Version))
			return nil
		},
	}
)

func Execute() error {
	root.AddCommand(
		server.RestCommand(),
		testCommand(),
	)
	return root.Execute()
}
