package proxmox

import (
	"context"
	"errors"
	"testing"

	"github.com/Telmate/proxmox-api-go/internal/mockServer"

	"github.com/Telmate/proxmox-api-go/internal/util"
	"github.com/Telmate/proxmox-api-go/test/data/test_data_network"
	"github.com/stretchr/testify/require"
)

func Test_NetworkInterfaceID_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		input  []string
		output error
	}{
		{name: `Valid NetworkInterfaceID`,
			input: test_data_network.NetworkInterfaceID_Legals()},
		{name: `Invalid Empty`,
			input:  []string{""},
			output: errors.New(NetworkInterfaceID_Error_Empty)},
		{name: `Invalid Length`,
			input:  []string{test_data_network.NetworkInterfaceID_Max_Illegal()},
			output: errors.New(NetworkInterfaceID_Error_Length)},
		{name: `Invalid Characters`,
			input:  test_data_network.NetworkInterfaceID_Error_Characters(),
			output: errors.New(NetworkInterfaceID_Error_Illegal)},
		{name: `Invalid Dot Path Segments`,
			input:  test_data_network.NetworkInterfaceID_Illegals(),
			output: errors.New(NetworkInterfaceID_Error_Illegal)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, input := range test.input {
				require.Equal(t, test.output, NetworkInterfaceID(input).Validate())
			}
		})
	}
}

func Test_NetworkInterfaceType_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		input  NetworkInterfaceType
		output error
	}{
		{name: `Valid bridge`,
			input:  NetworkInterfaceTypeBridge,
			output: nil},
		{name: `Valid bond`,
			input:  NetworkInterfaceTypeBond,
			output: nil},
		{name: `Valid OVSIntPort`,
			input:  NetworkInterfaceTypeOVSIntPort,
			output: nil},
		{name: `Invalid`,
			input:  "unknown",
			output: errors.New(NetworkInterfaceType_Error_Invalid)},
		{name: `Invalid Empty`,
			input:  "",
			output: errors.New(NetworkInterfaceType_Error_Invalid)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.output, test.input.Validate())
		})
	}
}

func Test_ConfigNetwork_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		input  ConfigNetwork
		output error
	}{
		{name: `Valid Create`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: "vmbr0",
				Type:  NetworkInterfaceTypeBridge,
			},
			output: nil},
		{name: `Valid Update`,
			input: ConfigNetwork{
				Node:      "pve",
				Iface:     "vmbr0",
				Type:      NetworkInterfaceTypeBridge,
				Autostart: util.Pointer(true),
			},
			output: nil},
		{name: `Invalid Node`,
			input: ConfigNetwork{
				Iface: "vmbr0",
				Type:  NetworkInterfaceTypeBridge,
			},
			output: errors.New(NodeName_Error_Empty)},
		{name: `Invalid Iface`,
			input: ConfigNetwork{
				Node: "pve",
				Type: NetworkInterfaceTypeBridge,
			},
			output: errors.New(NetworkInterfaceID_Error_Empty)},
		{name: `Invalid Type when missing`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: "vmbr0",
			},
			output: errors.New(NetworkInterfaceType_Error_Invalid)},
		{name: `Invalid Type when unknown`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: "vmbr0",
				Type:  "unknown",
			},
			output: errors.New(NetworkInterfaceType_Error_Invalid)},
		{name: `Invalid Address`,
			input: ConfigNetwork{
				Node:    "pve",
				Iface:   "vmbr0",
				Type:    NetworkInterfaceTypeBridge,
				Address: util.Pointer(IPv4Address("not-an-ip")),
			},
			output: errors.New(IPv4Address_Error_Invalid)},
		{name: `Invalid MTU`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: "vmbr0",
				Type:  NetworkInterfaceTypeBridge,
				MTU:   util.Pointer(MTU(100)),
			},
			output: errors.New(MTU_Error_Invalid)},
		{name: `Invalid Netmask6`,
			input: ConfigNetwork{
				Node:     "pve",
				Iface:    "vmbr0",
				Type:     NetworkInterfaceTypeBridge,
				Netmask6: util.Pointer(129),
			},
			output: errors.New(ConfigNetwork_Error_Netmask6Invalid)},
		{name: `Invalid VlanID`,
			input: ConfigNetwork{
				Node:   "pve",
				Iface:  "vmbr0",
				Type:   NetworkInterfaceTypeBridge,
				VlanID: util.Pointer(4095),
			},
			output: errors.New(ConfigNetwork_Error_VlanIDInvalid)},
		{name: `Zero OVSTag clears field`,
			input: ConfigNetwork{
				Node:   "pve",
				Iface:  "vmbr0",
				Type:   NetworkInterfaceTypeOVSIntPort,
				OVSTag: util.Pointer(0),
			},
			output: nil},
		{name: `Negative OVSTag`,
			input: ConfigNetwork{
				Node:   "pve",
				Iface:  "vmbr0",
				Type:   NetworkInterfaceTypeOVSIntPort,
				OVSTag: util.Pointer(-1),
			},
			output: errors.New(ConfigNetwork_Error_OVSTagInvalid)},
		{name: `OVSTag above max`,
			input: ConfigNetwork{
				Node:   "pve",
				Iface:  "vmbr0",
				Type:   NetworkInterfaceTypeOVSIntPort,
				OVSTag: util.Pointer(4095),
			},
			output: errors.New(ConfigNetwork_Error_OVSTagInvalid)},
		{name: `Zero VlanID clears field`,
			input: ConfigNetwork{
				Node:   "pve",
				Iface:  "vlan10",
				Type:   NetworkInterfaceTypeVlan,
				VlanID: util.Pointer(0),
			},
			output: nil},
		{name: `Negative VlanID`,
			input: ConfigNetwork{
				Node:   "pve",
				Iface:  "vlan10",
				Type:   NetworkInterfaceTypeVlan,
				VlanID: util.Pointer(-1),
			},
			output: errors.New(ConfigNetwork_Error_VlanIDInvalid)},
		{name: `Valid bond name`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: NetworkInterfaceID(test_data_network.NetworkInterfaceID_Bond_Legal()),
				Type:  NetworkInterfaceTypeBond,
			},
			output: nil},
		{name: `Invalid bond name`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: NetworkInterfaceID(test_data_network.NetworkInterfaceID_Bond_Illegal()),
				Type:  NetworkInterfaceTypeBond,
			},
			output: errors.New(NetworkInterfaceID_Error_BondName)},
		{name: `Invalid OVS bond name`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: NetworkInterfaceID(test_data_network.NetworkInterfaceID_Bond_Illegal()),
				Type:  NetworkInterfaceTypeOVSBond,
			},
			output: errors.New(NetworkInterfaceID_Error_BondName)},
		{name: `Bond naming rule does not apply to other types`,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: "testovsbr0",
				Type:  NetworkInterfaceTypeOVSBridge,
			},
			output: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.output, test.input.Validate())
		})
	}
}

func Test_ConfigNetwork_mapToApi(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		create bool
		input  ConfigNetwork
		output map[string]any
	}{
		{name: `Create minimal`,
			create: true,
			input: ConfigNetwork{
				Node:  "pve",
				Iface: "vmbr0",
				Type:  NetworkInterfaceTypeBridge,
			},
			output: map[string]any{
				"iface": "vmbr0",
				"type":  "bridge",
			}},
		{name: `Create full bridge`,
			create: true,
			input: ConfigNetwork{
				Node:            "pve",
				Iface:           "vmbr0",
				Type:            NetworkInterfaceTypeBridge,
				Autostart:       util.Pointer(true),
				Address:         util.Pointer(IPv4Address("192.168.1.10")),
				Netmask:         util.Pointer("24"),
				Gateway:         util.Pointer(IPv4Address("192.168.1.1")),
				BridgePorts:     util.Pointer("eth0 eth1"),
				BridgeVlanAware: util.Pointer(true),
				MTU:             util.Pointer(MTU(1500)),
				Comments:        util.Pointer("management bridge"),
			},
			output: map[string]any{
				"iface":             "vmbr0",
				"type":              "bridge",
				"autostart":         true,
				"address":           "192.168.1.10",
				"netmask":           "24",
				"gateway":           "192.168.1.1",
				"bridge_ports":      "eth0 eth1",
				"bridge_vlan_aware": true,
				"mtu":               "1500",
				"comments":          "management bridge",
			}},
		{name: `Update omits iface but keeps type`,
			create: false,
			input: ConfigNetwork{
				Node:      "pve",
				Iface:     "vmbr0",
				Type:      NetworkInterfaceTypeBridge,
				Autostart: util.Pointer(false),
			},
			output: map[string]any{
				"type":      "bridge",
				"autostart": false,
			}},
		{name: `Create omits zero-valued optional fields and false BridgeVlanAware`,
			create: true,
			input: ConfigNetwork{
				Node:            "pve",
				Iface:           "vmbr0",
				Type:            NetworkInterfaceTypeBridge,
				BridgeVlanAware: util.Pointer(false),
				Comments:        util.Pointer(""),
				MTU:             util.Pointer(MTU(0)),
				Netmask6:        util.Pointer(0),
				OVSTag:          util.Pointer(0),
				VlanID:          util.Pointer(0),
			},
			output: map[string]any{
				"iface": "vmbr0",
				"type":  "bridge",
			}},
		{name: `Update collects cleared optional fields into delete parameter`,
			create: false,
			input: ConfigNetwork{
				Node:               "pve",
				Iface:              "vmbr0",
				Type:               NetworkInterfaceTypeBridge,
				Address:            util.Pointer(IPv4Address("")),
				Address6:           util.Pointer(IPv6Address("")),
				BondMode:           util.Pointer(""),
				BondPrimary:        util.Pointer(""),
				BondXmitHashPolicy: util.Pointer(""),
				BridgePorts:        util.Pointer(""),
				BridgeVlanAware:    util.Pointer(false),
				CIDR:               util.Pointer(IPv4CIDR("")),
				CIDR6:              util.Pointer(IPv6CIDR("")),
				Comments:           util.Pointer(""),
				Comments6:          util.Pointer(""),
				Gateway:            util.Pointer(IPv4Address("")),
				Gateway6:           util.Pointer(IPv6Address("")),
				MTU:                util.Pointer(MTU(0)),
				Netmask:            util.Pointer(""),
				Netmask6:           util.Pointer(0),
				OVSBonds:           util.Pointer(""),
				OVSBridge:          util.Pointer(""),
				OVSOptions:         util.Pointer(""),
				OVSPorts:           util.Pointer(""),
				OVSTag:             util.Pointer(0),
				Slaves:             util.Pointer(""),
				VlanID:             util.Pointer(0),
				VlanRawDevice:      util.Pointer(""),
			},
			output: map[string]any{
				"type": "bridge",
				"delete": "address,address6,bond_mode,bond-primary,bond_xmit_hash_policy," +
					"bridge_ports,bridge_vlan_aware,cidr,cidr6,comments,comments6," +
					"gateway,gateway6,mtu,netmask,netmask6,ovs_bonds,ovs_bridge," +
					"ovs_options,ovs_ports,ovs_tag,slaves,vlan-id,vlan-raw-device",
			}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.output, test.input.mapToApi(test.create))
		})
	}
}

func Test_rawConfigNetwork_Get(t *testing.T) {
	t.Parallel()
	raw := &rawConfigNetwork{
		node:  "pve",
		iface: "vmbr0",
		a: map[string]any{
			"type":              "bridge",
			"address":           "192.168.1.10",
			"netmask":           "24",
			"gateway":           "192.168.1.1",
			"autostart":         float64(1),
			"bridge_ports":      "eth0 eth1",
			"bridge_vlan_aware": float64(1),
			"mtu":               float64(1500),
			"comments":          "management bridge",
			"vlan-id":           float64(100),
		},
	}
	config := raw.Get()
	require.Equal(t, ConfigNetwork{
		Node:            "pve",
		Iface:           "vmbr0",
		Type:            NetworkInterfaceTypeBridge,
		Address:         util.Pointer(IPv4Address("192.168.1.10")),
		Netmask:         util.Pointer("24"),
		Gateway:         util.Pointer(IPv4Address("192.168.1.1")),
		Autostart:       util.Pointer(true),
		BridgePorts:     util.Pointer("eth0 eth1"),
		BridgeVlanAware: util.Pointer(true),
		MTU:             util.Pointer(MTU(1500)),
		Comments:        util.Pointer("management bridge"),
		VlanID:          util.Pointer(100),
	}, config)
}

func Test_networkInterfaceNotFound(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		input  error
		output bool
	}{
		{name: `Confirmed PVE not-found shape`,
			input: &ApiError{
				Code:    "400",
				Message: "Parameter verification failed.",
				Errors:  map[string]any{"iface": "interface does not exist"},
			},
			output: true},
		{name: `ApiError without iface detail`,
			input: &ApiError{
				Code:    "500",
				Message: "some other failure",
			},
			output: false},
		{name: `ApiError with unrelated iface detail`,
			input: &ApiError{
				Code:    "400",
				Message: "Parameter verification failed.",
				Errors:  map[string]any{"iface": "value does not match the regex pattern"},
			},
			output: false},
		{name: `Non-ApiError`,
			input:  errors.New("boom"),
			output: false},
		{name: `Nil error`,
			input:  nil,
			output: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.output, networkInterfaceNotFound(test.input))
		})
	}
}

func Test_rawNetworkInterfaces_AsMap(t *testing.T) {
	t.Parallel()
	raw := &rawNetworkInterfaces{
		node: "pve",
		a: []any{
			map[string]any{"iface": "vmbr0", "type": "bridge"},
			map[string]any{"iface": "eth0", "type": "eth"},
		},
	}
	interfaces := raw.AsMap()
	require.Len(t, interfaces, 2)
	require.Equal(t, NetworkInterfaceTypeBridge, interfaces["vmbr0"].GetType())
	require.Equal(t, NetworkInterfaceTypeEth, interfaces["eth0"].GetType())
	require.Equal(t, NodeName("pve"), interfaces["vmbr0"].GetNode())
}

func Test_networkClient_Read_Errors(t *testing.T) {
	t.Parallel()
	server, c := testMockServerInit(t)
	c.featureFlags = FeatureFlags{PanicOnInvalidTask: true}
	netClient := c.New().Network

	t.Run("NotFound returns ExistenceError", func(t *testing.T) {
		server.Set(mockServer.RequestsErrorHandled(
			"/nodes/pve/network/vmbr99",
			mockServer.GET,
			mockServer.JsonError(400, map[string]any{
				"message": "Parameter verification failed.\n",
				"data":    nil,
				"errors":  map[string]any{"iface": "interface does not exist"},
			}),
		), t)
		raw, err := netClient.Read(context.Background(), "pve", "vmbr99")
		require.Nil(t, raw)
		require.Error(t, err)
		require.ErrorIs(t, err, Error.ResourceDoesNotExist())
		var existErr *ExistenceError
		require.ErrorAs(t, err, &existErr)
		require.Equal(t, ResourceTypeNetwork, existErr.Resource)
		server.Clear(t)
	})

	t.Run("500 preserves plain HTTP error", func(t *testing.T) {
		server.Set(mockServer.RequestsError("/nodes/pve/network/vmbr99", mockServer.GET, 500, 3), t)
		raw, err := netClient.Read(context.Background(), "pve", "vmbr99")
		require.Nil(t, raw)
		require.Equal(t, errors.New(mockServer.InternalServerError), err)
		require.NotErrorIs(t, err, Error.ResourceDoesNotExist())
		server.Clear(t)
	})

	t.Run("400 validation error preserves ApiError", func(t *testing.T) {
		server.Set(mockServer.RequestsErrorHandled(
			"/nodes/pve/network/vmbr99",
			mockServer.GET,
			mockServer.JsonError(400, map[string]any{
				"message": "Parameter verification failed.\n",
				"errors":  map[string]any{"node": "invalid node"},
			}),
		), t)
		raw, err := netClient.Read(context.Background(), "pve", "vmbr99")
		require.Nil(t, raw)
		require.Error(t, err)
		require.NotErrorIs(t, err, Error.ResourceDoesNotExist())
		var apiErr *ApiError
		require.ErrorAs(t, err, &apiErr)
		require.Equal(t, "invalid node", apiErr.Errors["node"])
		server.Clear(t)
	})

	t.Run("403 preserves PermissionError", func(t *testing.T) {
		server.Set(mockServer.RequestsErrorHandled(
			"/nodes/pve/network/vmbr99",
			mockServer.GET,
			mockServer.JsonError(403, map[string]any{
				"message": "Permission check failed (/nodes/pve, Sys.Audit)\n",
			}),
		), t)
		raw, err := netClient.Read(context.Background(), "pve", "vmbr99")
		require.Nil(t, raw)
		require.Error(t, err)
		require.NotErrorIs(t, err, Error.ResourceDoesNotExist())
		var permErr *PermissionError
		require.ErrorAs(t, err, &permErr)
		server.Clear(t)
	})
}

func Test_networkClient_Revert_NoTaskUnderPanicFlag(t *testing.T) {
	t.Parallel()
	server, c := testMockServerInit(t)
	c.featureFlags = FeatureFlags{PanicOnInvalidTask: true}
	server.Set(mockServer.RequestsDelete("/nodes/pve/network", map[string]any{}), t)
	require.NoError(t, c.New().Network.Revert(context.Background(), "pve"))
	server.Clear(t)
}

func Test_rawConfigNetwork_NilAndNullGuards(t *testing.T) {
	t.Parallel()
	var nilRaw *rawConfigNetwork
	require.Equal(t, ConfigNetwork{}, nilRaw.Get())

	raw := &rawConfigNetwork{
		node:  "pve",
		iface: "vmbr99",
		a: map[string]any{
			"type":              nil,
			"address":           nil,
			"address6":          nil,
			"autostart":         nil,
			"bond_mode":         nil,
			"bond-primary":      nil,
			"bridge_ports":      nil,
			"bridge_vlan_aware": nil,
			"comments":          nil,
			"comments6":         nil,
			"gateway":           nil,
			"gateway6":          nil,
			"mtu":               nil,
			"netmask":           nil,
			"netmask6":          nil,
			"ovs_bonds":         nil,
			"ovs_bridge":        nil,
			"ovs_options":       nil,
			"ovs_ports":         nil,
			"ovs_tag":           nil,
			"slaves":            nil,
			"vlan-id":           nil,
			"vlan-raw-device":   nil,
		},
	}
	got := raw.Get()
	require.Equal(t, NodeName("pve"), got.Node)
	require.Equal(t, NetworkInterfaceID("vmbr99"), got.Iface)
	require.Equal(t, NetworkInterfaceType(""), got.Type)
	require.Nil(t, got.Address)
	require.Nil(t, got.MTU)
	require.Nil(t, got.Netmask6)
	require.Nil(t, got.OVSTag)
	require.Nil(t, got.VlanID)
	require.Equal(t, util.Pointer(false), got.Autostart)
	require.Equal(t, util.Pointer(false), got.BridgeVlanAware)
}

func Test_rawNetworkInterfaces_SafeAssertions(t *testing.T) {
	t.Parallel()
	var nilList *rawNetworkInterfaces
	require.Nil(t, nilList.AsArray())
	require.Nil(t, nilList.AsMap())
	require.Equal(t, 0, nilList.Len())

	raw := &rawNetworkInterfaces{
		node: "pve",
		a: []any{
			map[string]any{"iface": "vmbr0", "type": "bridge"},
			nil,
			"unexpected-non-map",
		},
	}
	arr := raw.AsArray()
	require.Len(t, arr, 1)
	require.Equal(t, NetworkInterfaceID("vmbr0"), arr[0].GetIface())
	m := raw.AsMap()
	require.Len(t, m, 1)
	count := 0
	for range raw.Iter() {
		count++
	}
	require.Equal(t, 1, count)
}

func Test_networkClient_NullDataReturnsDecodeError(t *testing.T) {
	t.Parallel()
	server, c := testMockServerInit(t)
	netClient := c.New().Network

	t.Run("Read on null data", func(t *testing.T) {
		server.Set(mockServer.RequestsGetJson("/nodes/pve/network/vmbr99", map[string]any{"data": nil}), t)
		raw, err := netClient.Read(context.Background(), "pve", "vmbr99")
		require.Nil(t, raw)
		require.Error(t, err)
		var decodeErr *ResponseDecodeError
		require.ErrorAs(t, err, &decodeErr)
		server.Clear(t)
	})

	t.Run("Exists on null data", func(t *testing.T) {
		server.Set(mockServer.RequestsGetJson("/nodes/pve/network/vmbr99", map[string]any{"data": nil}), t)
		exists, err := netClient.Exists(context.Background(), "pve", "vmbr99")
		require.False(t, exists)
		require.Error(t, err)
		var decodeErr *ResponseDecodeError
		require.ErrorAs(t, err, &decodeErr)
		server.Clear(t)
	})
}

func Test_rawConfigNetwork_GetMTU_OverflowGuard(t *testing.T) {
	t.Parallel()
	require.Equal(t, util.Pointer(MTU(1500)), (&rawConfigNetwork{a: map[string]any{"mtu": float64(1500)}}).GetMTU())
	require.Nil(t, (&rawConfigNetwork{a: map[string]any{"mtu": float64(-1)}}).GetMTU())
	require.Nil(t, (&rawConfigNetwork{a: map[string]any{"mtu": float64(70000)}}).GetMTU())
}
