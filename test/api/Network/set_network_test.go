package api_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/Telmate/proxmox-api-go/internal/pad"
	"github.com/Telmate/proxmox-api-go/internal/util"
	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/stretchr/testify/require"
)

func Test_Network_Set(t *testing.T) {
	t.Parallel()
	c, node := networkTestClient(t)
	const iface = pveSDK.NetworkInterfaceID("apitestse0")
	ctx := context.Background()
	cleanupNetworkInterface(t, c, node, iface)
	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{name: `Ensure interface does not exist`,
			test: func(t *testing.T) {
				existed, err := c.Delete(ctx, node, iface)
				require.NoError(t, err)
				require.False(t, existed)
			}},
		{name: `Set creates when absent`,
			test: func(t *testing.T) {
				require.NoError(t, c.Set(ctx, pveSDK.ConfigNetwork{
					Node:     node,
					Iface:    iface,
					Type:     pveSDK.NetworkInterfaceTypeBridge,
					Comments: util.Pointer("created via Set"),
				}))
				raw, err := c.Read(ctx, node, iface)
				require.NoError(t, err)
				require.Equal(t, util.Pointer("created via Set"), raw.Get().Comments)
			}},
		{name: `Set updates when present`,
			test: func(t *testing.T) {
				require.NoError(t, c.Set(ctx, pveSDK.ConfigNetwork{
					Node:     node,
					Iface:    iface,
					Type:     pveSDK.NetworkInterfaceTypeBridge,
					Comments: util.Pointer("updated via Set"),
				}))
				raw, err := c.Read(ctx, node, iface)
				require.NoError(t, err)
				require.Equal(t, util.Pointer("updated via Set"), raw.Get().Comments)
			}},
		{name: `Delete`,
			test: func(t *testing.T) {
				existed, err := c.Delete(ctx, node, iface)
				require.NoError(t, err)
				require.True(t, existed)
			}},
	}
	for i, test := range tests {
		t.Run(pad.Left(strconv.Itoa(i), 2, '0')+" "+test.name, test.test)
	}
}
