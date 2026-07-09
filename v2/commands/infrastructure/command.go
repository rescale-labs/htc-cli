package infrastructure

import (
	"github.com/spf13/cobra"
)

var InfrastructureCmd = &cobra.Command{
	Use:   "infrastructure",
	Short: "Commands for managing HTC infrastructure",
}

func init() {
	InfrastructureCmd.AddCommand(CloudAccountsCmd)
}
