package network

import (
	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var apply_networkCmd = &cobra.Command{
	Use:   "apply NODE",
	Short: "Activates the pending network configuration on the specified node (same effect as `ifreload -a`)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := cli.NewClient().New().Network.Apply(cli.Context(), proxmox.NodeName(args[0])); err != nil {
			return err
		}
		networkCmd.Printf("Network configuration on node (%s) has been applied\n", args[0])
		return nil
	},
}

func init() {
	networkCmd.AddCommand(apply_networkCmd)
}
