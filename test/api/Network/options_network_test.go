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

func Test_Network_OptionsAndFieldDeletion(t *testing.T) {
	t.Parallel()
	c, node := networkTestClient(t)
	const (
		bridgeIface = pveSDK.NetworkInterfaceID("apitestopt0")
		bridgeOff   = pveSDK.NetworkInterfaceID("apitestoff0")
		bondIface   = pveSDK.NetworkInterfaceID("bond99")
		vlanIface   = pveSDK.NetworkInterfaceID("vlan99")
	)
	ctx := context.Background()
	cleanupNetworkInterface(t, c, node, vlanIface)
	cleanupNetworkInterface(t, c, node, bondIface)
	cleanupNetworkInterface(t, c, node, bridgeOff)
	cleanupNetworkInterface(t, c, node, bridgeIface)

	tests := []struct {
		name string
		test func(t *testing.T)
	}{
		{name: `Ensure interfaces do not exist`,
			test: func(t *testing.T) {
				for _, iface := range []pveSDK.NetworkInterfaceID{vlanIface, bondIface, bridgeOff, bridgeIface} {
					_, err := c.Delete(ctx, node, iface)
					require.NoError(t, err)
				}
			}},
		{name: `Create bridge with BridgeVlanAware false keeps it disabled`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, pveSDK.ConfigNetwork{
					Node:            node,
					Iface:           bridgeOff,
					Type:            pveSDK.NetworkInterfaceTypeBridge,
					Autostart:       util.Pointer(false),
					BridgeVlanAware: util.Pointer(false),
				}))
				raw, err := c.Read(ctx, node, bridgeOff)
				require.NoError(t, err)
				require.False(t, raw.GetBridgeVlanAware())
				require.False(t, raw.GetAutostart())
			}},
		{name: `Create dual-stack bridge with CIDR, CIDR6, MTU, multiline comments, and BridgeVlanAware true`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, pveSDK.ConfigNetwork{
					Node:            node,
					Iface:           bridgeIface,
					Type:            pveSDK.NetworkInterfaceTypeBridge,
					Autostart:       util.Pointer(true),
					BridgeVlanAware: util.Pointer(true),
					CIDR:            util.Pointer(pveSDK.IPv4CIDR("198.51.100.10/24")),
					CIDR6:           util.Pointer(pveSDK.IPv6CIDR("fd00:99::10/64")),
					MTU:             util.Pointer(pveSDK.MTU(1500)),
					Comments:        util.Pointer("line one\nline two"),
				}))
				raw, err := c.Read(ctx, node, bridgeIface)
				require.NoError(t, err)
				got := raw.Get()
				require.Equal(t, util.Pointer(true), got.Autostart)
				require.Equal(t, util.Pointer(true), got.BridgeVlanAware)
				require.Equal(t, util.Pointer(pveSDK.IPv4CIDR("198.51.100.10/24")), got.CIDR)
				require.Equal(t, util.Pointer(pveSDK.IPv4Address("198.51.100.10")), got.Address)
				require.Equal(t, util.Pointer("24"), got.Netmask)
				require.Equal(t, util.Pointer(pveSDK.IPv6CIDR("fd00:99::10/64")), got.CIDR6)
				require.Equal(t, util.Pointer(pveSDK.IPv6Address("fd00:99::10")), got.Address6)
				require.Equal(t, util.Pointer(64), got.Netmask6)
				require.Equal(t, util.Pointer(pveSDK.MTU(1500)), got.MTU)
				require.Equal(t, util.Pointer("line one\nline two"), got.Comments)
			}},
		{name: `Create duplicate interface returns ApiError`,
			test: func(t *testing.T) {
				err := c.Create(ctx, pveSDK.ConfigNetwork{
					Node:  node,
					Iface: bridgeIface,
					Type:  pveSDK.NetworkInterfaceTypeBridge,
				})
				require.Error(t, err)
				var apiErr *pveSDK.ApiError
				require.ErrorAs(t, err, &apiErr)
			}},
		{name: `Update clears optional fields via delete parameter`,
			test: func(t *testing.T) {
				require.NoError(t, c.Update(ctx, pveSDK.ConfigNetwork{
					Node:            node,
					Iface:           bridgeIface,
					Type:            pveSDK.NetworkInterfaceTypeBridge,
					Autostart:       util.Pointer(false),
					BridgeVlanAware: util.Pointer(false),
					CIDR:            util.Pointer(pveSDK.IPv4CIDR("198.51.100.20/24")),
					CIDR6:           util.Pointer(pveSDK.IPv6CIDR("")),
					MTU:             util.Pointer(pveSDK.MTU(0)),
					Comments:        util.Pointer(""),
				}))
				raw, err := c.Read(ctx, node, bridgeIface)
				require.NoError(t, err)
				got := raw.Get()
				require.Equal(t, util.Pointer(false), got.Autostart)
				require.Equal(t, util.Pointer(false), got.BridgeVlanAware)
				require.Equal(t, util.Pointer(pveSDK.IPv4CIDR("198.51.100.20/24")), got.CIDR)
				require.Nil(t, got.CIDR6)
				require.Nil(t, got.Address6)
				require.Nil(t, got.MTU)
				require.Nil(t, got.Comments)
			}},
		{name: `Create Linux bond with layer3+4 hash policy and clear it on update`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, pveSDK.ConfigNetwork{
					Node:               node,
					Iface:              bondIface,
					Type:               pveSDK.NetworkInterfaceTypeBond,
					Autostart:          util.Pointer(false),
					BondMode:           util.Pointer("802.3ad"),
					BondXmitHashPolicy: util.Pointer("layer3+4"),
				}))
				raw, err := c.Read(ctx, node, bondIface)
				require.NoError(t, err)
				require.Equal(t, util.Pointer("802.3ad"), raw.GetBondMode())
				require.Equal(t, util.Pointer("layer3+4"), raw.GetBondXmitHashPolicy())

				require.NoError(t, c.Update(ctx, pveSDK.ConfigNetwork{
					Node:               node,
					Iface:              bondIface,
					Type:               pveSDK.NetworkInterfaceTypeBond,
					BondMode:           util.Pointer("802.3ad"),
					BondXmitHashPolicy: util.Pointer(""),
				}))
				raw, err = c.Read(ctx, node, bondIface)
				require.NoError(t, err)
				require.Nil(t, raw.GetBondXmitHashPolicy())
			}},
		{name: `Create VLAN interface on isolated bridge`,
			test: func(t *testing.T) {
				require.NoError(t, c.Create(ctx, pveSDK.ConfigNetwork{
					Node:          node,
					Iface:         vlanIface,
					Type:          pveSDK.NetworkInterfaceTypeVlan,
					Autostart:     util.Pointer(false),
					VlanID:        util.Pointer(99),
					VlanRawDevice: util.Pointer(bridgeIface.String()),
				}))
				raw, err := c.Read(ctx, node, vlanIface)
				require.NoError(t, err)
				require.Equal(t, util.Pointer(99), raw.GetVlanID())
				require.Equal(t, util.Pointer(bridgeIface.String()), raw.GetVlanRawDevice())
			}},
		{name: `Update non-existent interface returns error`,
			test: func(t *testing.T) {
				err := c.Update(ctx, pveSDK.ConfigNetwork{
					Node:  node,
					Iface: "apitestmiss0",
					Type:  pveSDK.NetworkInterfaceTypeBridge,
				})
				require.Error(t, err)
			}},
		{name: `Cleanup interfaces`,
			test: func(t *testing.T) {
				for _, iface := range []pveSDK.NetworkInterfaceID{vlanIface, bondIface, bridgeOff, bridgeIface} {
					existed, err := c.Delete(ctx, node, iface)
					require.NoError(t, err)
					require.True(t, existed)
				}
			}},
	}
	for i, test := range tests {
		t.Run(pad.Left(strconv.Itoa(i), 2, '0')+" "+test.name, test.test)
	}
}
