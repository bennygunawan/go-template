package cmd

import "github.com/spf13/cobra"

const (
	AppName = "App"
	Version = "0.0.1"
)

var (
	root = &cobra.Command{
		Use:     AppName,
		Version: Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
)

func Execute() error {
	root.AddCommand()
	return root.Execute()
}
