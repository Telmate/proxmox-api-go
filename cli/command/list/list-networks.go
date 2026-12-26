package list

import (
	"github.com/Telmate/proxmox-api-go/cli"
	"github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/spf13/cobra"
)

var list_networksCmd = &cobra.Command{
	Use:   "networks NODE",
	Short: "Prints a list of network interfaces on the specified node in raw json format",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := cli.NewClient().New().Network.List(cli.Context(), proxmox.NodeName(args[0]))
		if err != nil {
			return err
		}
		rawInterfaces := raw.AsArray()
		configs := make([]proxmox.ConfigNetwork, len(rawInterfaces))
		for i := range rawInterfaces {
			configs[i] = rawInterfaces[i].Get()
		}
		cli.PrintFormattedJson(listCmd.OutOrStdout(), configs)
		return nil
	}}

func init() { listCmd.AddCommand(list_networksCmd) }
