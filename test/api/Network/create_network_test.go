package api_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/Telmate/proxmox-api-go/internal/body"
	"github.com/Telmate/proxmox-api-go/internal/pad"
	"github.com/Telmate/proxmox-api-go/internal/util"
	pveSDK "github.com/Telmate/proxmox-api-go/proxmox"
	"github.com/stretchr/testify/require"
)

func Test_Network_Create(t *testing.T) {
	t.Parallel()
	c, node := networkTestClient(t)
	const iface = pveSDK.NetworkInterfaceID("apitestcr0")
	config := pveSDK.ConfigNetwork{
		Node:      node,
		Iface:     iface,
		Type:      pveSDK.NetworkInterfaceTypeBridge,
		Autostart: util.Pointer(false),
		Comments:  util.Pointer("Test Comment" + body.Symbols),
	}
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
				_, err = c.Read(ctx, node, iface)
				require.ErrorIs(t, err, pveSDK.Error.ResourceDoesNotExist())
			}},
		{name: `Create`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, config))
			}},
		{name: `Read`,
			test: func(t *testing.T) {
				raw, err := c.Read(ctx, node, iface)
				require.NoError(t, err)
				got := raw.Get()
				require.Equal(t, pveSDK.NetworkInterfaceTypeBridge, got.Type)
				require.Equal(t, config.Autostart, got.Autostart)
				require.Equal(t, config.Comments, got.Comments)
			}},
		{name: `Exists`,
			test: func(t *testing.T) {
				exists, err := c.Exists(ctx, node, iface)
				require.NoError(t, err)
				require.True(t, exists)
			}},
		{name: `Delete`,
			test: func(t *testing.T) {
				existed, err := c.Delete(ctx, node, iface)
				require.NoError(t, err)
				require.True(t, existed)
			}},
		{name: `Delete again`,
			test: func(t *testing.T) {
				existed, err := c.Delete(ctx, node, iface)
				require.NoError(t, err)
				require.False(t, existed)
			}},
	}
	for i, test := range tests {
		t.Run(pad.Left(strconv.Itoa(i), 2, '0')+" "+test.name, test.test)
	}
}
