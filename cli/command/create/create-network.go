package create

import (
	"encoding/json"

	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var create_networkCmd = &cobra.Command{
	Use:   "network NODE IFACE",
	Short: "Creates a new network interface on the specified node",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		var config proxmox.ConfigNetwork
		if err := json.Unmarshal(cli.NewConfig(), &config); err != nil {
			return err
		}
		config.Node = proxmox.NodeName(args[0])
		config.Iface = proxmox.NetworkInterfaceID(args[1])
		if err := cli.NewClient().New().Network.Create(cli.Context(), config); err != nil {
			return err
		}
		cli.PrintItemCreated(CreateCmd.OutOrStdout(), args[1], "Network interface")
		return nil
	}}

func init() { CreateCmd.AddCommand(create_networkCmd) }
