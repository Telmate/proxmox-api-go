package delete

import (
	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var delete_networkCmd = &cobra.Command{
	Use:   "network NODE IFACE",
	Short: "Deletes the specified network interface",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := cli.NewClient().New().Network.Delete(cli.Context(), proxmox.NodeName(args[0]), proxmox.NetworkInterfaceID(args[1])); err != nil {
			return err
		}
		cli.PrintItemDeleted(deleteCmd.OutOrStdout(), args[1], "Network interface")
		return nil
	},
}

func init() {
	deleteCmd.AddCommand(delete_networkCmd)
}
