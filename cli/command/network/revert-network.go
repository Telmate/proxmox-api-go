package network

import (
	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var revert_networkCmd = &cobra.Command{
	Use:   "revert NODE",
	Short: "Discards the pending (not yet applied) network configuration changes on the specified node",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := cli.NewClient().New().Network.Revert(cli.Context(), proxmox.NodeName(args[0])); err != nil {
			return err
		}
		networkCmd.Printf("Pending network configuration on node (%s) has been reverted\n", args[0])
		return nil
	},
}

func init() {
	networkCmd.AddCommand(revert_networkCmd)
}
