package api_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/Telmate/proxmox-api-go/internal/pad"
	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/stretchr/testify/require"
)

func Test_Network_List(t *testing.T) {
	t.Parallel()
	c, node := networkTestClient(t)
	configs := []pveSDK.ConfigNetwork{
		{Node: node, Iface: "apitestl00", Type: pveSDK.NetworkInterfaceTypeBridge},
		{Node: node, Iface: "apitestl01", Type: pveSDK.NetworkInterfaceTypeBridge},
		{Node: node, Iface: "apitestl02", Type: pveSDK.NetworkInterfaceTypeBridge},
	}
	ctx := context.Background()
	for _, config := range configs {
		cleanupNetworkInterface(t, c, node, config.Iface)
	}
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{name: `Ensure interfaces do not exist`,
			test: func(t *testing.T) {
				for _, config := range configs {
					existed, err := c.Delete(ctx, node, config.Iface)
					require.NoError(t, err)
					require.False(t, existed)
				}
			}},
		{name: `Create interfaces`,
			test: func(t *testing.T) {
				for _, config := range configs {
					require.NoError(t, c.Create(ctx, config))
				}
			}},
		{name: `List`,
			test: func(t *testing.T) {
				raw, err := c.List(ctx, node)
				require.NoError(t, err)
				require.GreaterOrEqual(t, raw.Len(), len(configs))
				rawMap := raw.AsMap()
				for _, config := range configs {
					rawConfig, exists := rawMap[config.Iface]
					require.True(t, exists, "interface %q not found in list", config.Iface)
					require.Equal(t, config.Type, rawConfig.GetType())
				}
			}},
		{name: `Delete interfaces`,
			test: func(t *testing.T) {
				for _, config := range configs {
					existed, err := c.Delete(ctx, node, config.Iface)
					require.NoError(t, err)
					require.True(t, existed)
				}
			}},
	}
	for i, test := range tests {
		t.Run(pad.Left(strconv.Itoa(i), 2, '0')+" "+test.name, test.test)
	}
}
