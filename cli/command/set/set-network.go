package set

import (
	"encoding/json"

	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var set_networkCmd = &cobra.Command{
	Use:   "network NODE IFACE",
	Short: "Sets the current state of the specified network interface",
	Long: `Sets the current state of the specified network interface.
Depending on the current state of the interface, it will be created or updated.
The config can be set with the --file flag or piped from stdin.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		var config proxmox.ConfigNetwork
		if err := json.Unmarshal(cli.NewConfig(), &config); err != nil {
			return err
		}
		config.Node = proxmox.NodeName(args[0])
		config.Iface = proxmox.NetworkInterfaceID(args[1])
		if err := cli.NewClient().New().Network.Set(cli.Context(), config); err != nil {
			return err
		}
		cli.PrintItemSet(setCmd.OutOrStdout(), args[1], "Network interface")
		return nil
	}}

func init() { setCmd.AddCommand(set_networkCmd) }
