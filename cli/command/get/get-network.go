package get

import (
	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var get_networkCmd = &cobra.Command{
	Use:   "network NODE IFACE",
	Short: "Gets the configuration of the specified network interface",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		rawConfig, err := cli.NewClient().New().Network.Read(cli.Context(), proxmox.NodeName(args[0]), proxmox.NetworkInterfaceID(args[1]))
		if err != nil {
			return err
		}
		cli.PrintFormattedJson(GetCmd.OutOrStdout(), rawConfig.Get())
		return nil
	},
}

func init() {
	GetCmd.AddCommand(get_networkCmd)
}
