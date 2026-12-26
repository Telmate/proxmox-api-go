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

// Apply and Revert act on the whole node's pending network config, not just one interface.
// Unlike the other tests in this package, this one deliberately does not call t.Parallel():
// go test only starts running t.Parallel() tests concurrently with each other once every
// non-parallel top-level test has finished, so keeping this one sequential guarantees it
// can't Revert() away another test's not-yet-deleted pending interface.
func Test_Network_ApplyRevert(t *testing.T) {
	c, node := networkTestClient(t)
	const iface = pveSDK.NetworkInterfaceID("apitestar0")
	config := pveSDK.ConfigNetwork{
		Node:      node,
		Iface:     iface,
		Type:      pveSDK.NetworkInterfaceTypeBridge,
		Autostart: util.Pointer(false),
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
				require.NoError(t, c.Apply(ctx, node))
			}},
		{name: `Create pending`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, config))
			}},
		{name: `Revert discards the pending create`,
			test: func(t *testing.T) {
				require.NoError(t, c.Revert(ctx, node))
				exists, err := c.Exists(ctx, node, iface)
				require.NoError(t, err)
				require.False(t, exists)
			}},
		{name: `Create again`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, config))
			}},
		{name: `Apply persists it`,
			test: func(t *testing.T) {
				require.NoError(t, c.Apply(ctx, node))
				exists, err := c.Exists(ctx, node, iface)
				require.NoError(t, err)
				require.True(t, exists)
			}},
		{name: `Cleanup`,
			test: func(t *testing.T) {
				existed, err := c.Delete(ctx, node, iface)
				require.NoError(t, err)
				require.True(t, existed)
				require.NoError(t, c.Apply(ctx, node))
			}},
	}
	for i, test := range tests {
		t.Run(pad.Left(strconv.Itoa(i), 2, '0')+" "+test.name, test.test)
	}
}
