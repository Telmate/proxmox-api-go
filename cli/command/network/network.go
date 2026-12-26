package network

import (
	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/spf13/cobra"
)

var networkCmd = &cobra.Command{
	Use:   "network",
	Short: "With this command you can activate or revert the pending network configuration of a node",
}

func init() {
	cli.RootCmd.AddCommand(networkCmd)
}
