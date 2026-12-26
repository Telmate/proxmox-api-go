package proxmox

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"math"
	"regexp"
	"strings"

	"github.com/Telmate/proxmox-api-go/internal/noCopy"
	"github.com/Telmate/proxmox-api-go/internal/parse"
	"github.com/Telmate/proxmox-api-go/internal/util"
)

type (
	// NetworkInterface manages the network interface configuration of a node (/nodes/{node}/network).
	NetworkInterface interface {
		Create(ctx context.Context, config ConfigNetwork) error
		CreateNoCheck(ctx context.Context, config ConfigNetwork) error

		// Delete removes the network interface from the node.
		// Returns true if the interface existed and was deleted, false if it did not exist.
		Delete(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error)
		DeleteNoCheck(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error)

		Exists(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error)
		ExistsNoCheck(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error)

		List(ctx context.Context, node NodeName) (RawNetworkInterfaces, error)
		ListNoCheck(ctx context.Context, node NodeName) (RawNetworkInterfaces, error)

		Read(ctx context.Context, node NodeName, iface NetworkInterfaceID) (RawConfigNetwork, error)
		ReadNoCheck(ctx context.Context, node NodeName, iface NetworkInterfaceID) (RawConfigNetwork, error)

		// Set creates the interface if it does not exist yet, or updates it otherwise.
		Set(ctx context.Context, config ConfigNetwork) error
		SetNoCheck(ctx context.Context, config ConfigNetwork) error

		Update(ctx context.Context, config ConfigNetwork) error
		UpdateNoCheck(ctx context.Context, config ConfigNetwork) error

		// Apply activates the pending network configuration on the node (same effect as `ifreload -a`).
		Apply(ctx context.Context, node NodeName) error
		ApplyNoCheck(ctx context.Context, node NodeName) error

		// Revert discards the pending (not yet applied) network configuration changes on the node.
		Revert(ctx context.Context, node NodeName) error
		RevertNoCheck(ctx context.Context, node NodeName) error
	}

	networkClient struct {
		_         noCopy.True
		api       *clientAPI
		oldClient *Client
	}
)

var _ NetworkInterface = (*networkClient)(nil)

func (c *networkClient) Create(ctx context.Context, config ConfigNetwork) error {
	if err := config.Validate(); err != nil {
		return err
	}
	return c.CreateNoCheck(ctx, config)
}

func (c *networkClient) CreateNoCheck(ctx context.Context, config ConfigNetwork) error {
	return c.api.post(ctx, "/nodes/"+config.Node.String()+"/network", new(paramsToBody(config.mapToApi(true))))
}

func (c *networkClient) Delete(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error) {
	if err := node.Validate(); err != nil {
		return false, err
	}
	if err := iface.Validate(); err != nil {
		return false, err
	}
	return c.DeleteNoCheck(ctx, node, iface)
}

func (c *networkClient) DeleteNoCheck(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error) {
	err := c.api.delete(ctx, "/nodes/"+node.String()+"/network/"+iface.String())
	if err != nil {
		if networkInterfaceNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (c *networkClient) Exists(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error) {
	if err := node.Validate(); err != nil {
		return false, err
	}
	if err := iface.Validate(); err != nil {
		return false, err
	}
	return c.ExistsNoCheck(ctx, node, iface)
}

func (c *networkClient) ExistsNoCheck(ctx context.Context, node NodeName, iface NetworkInterfaceID) (bool, error) {
	_, err := c.readRaw(ctx, node, iface)
	if err != nil {
		if networkInterfaceNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (c *networkClient) List(ctx context.Context, node NodeName) (RawNetworkInterfaces, error) {
	if err := node.Validate(); err != nil {
		return nil, err
	}
	return c.ListNoCheck(ctx, node)
}

func (c *networkClient) ListNoCheck(ctx context.Context, node NodeName) (RawNetworkInterfaces, error) {
	raw, err := c.api.getList(ctx, "/nodes/"+node.String()+"/network", "network", "list")
	if err != nil {
		return nil, err
	}
	return &rawNetworkInterfaces{a: raw, node: node}, nil
}

func (c *networkClient) Read(ctx context.Context, node NodeName, iface NetworkInterfaceID) (RawConfigNetwork, error) {
	if err := node.Validate(); err != nil {
		return nil, err
	}
	if err := iface.Validate(); err != nil {
		return nil, err
	}
	return c.ReadNoCheck(ctx, node, iface)
}

func (c *networkClient) ReadNoCheck(ctx context.Context, node NodeName, iface NetworkInterfaceID) (RawConfigNetwork, error) {
	raw, err := c.readRaw(ctx, node, iface)
	if err != nil {
		if networkInterfaceNotFound(err) {
			return nil, newExistenceError(ResourceTypeNetwork)
		}
		return nil, err
	}
	return &rawConfigNetwork{a: raw, node: node, iface: iface}, nil
}

func (c *networkClient) readRaw(ctx context.Context, node NodeName, iface NetworkInterfaceID) (map[string]any, error) {
	var data map[string]any
	if err := c.api.getData(ctx, &data, "network interface CONFIG", "/nodes/"+node.String()+"/network/"+iface.String()); err != nil {
		return nil, err
	}
	if raw, ok := data["data"].(map[string]any); ok {
		return raw, nil
	}
	return nil, newResponseDecodeError("network interface CONFIG", nil)
}

func (c *networkClient) Set(ctx context.Context, config ConfigNetwork) error {
	if err := config.Validate(); err != nil {
		return err
	}
	return c.SetNoCheck(ctx, config)
}

func (c *networkClient) SetNoCheck(ctx context.Context, config ConfigNetwork) error {
	exists, err := c.ExistsNoCheck(ctx, config.Node, config.Iface)
	if err != nil {
		return err
	}
	if !exists {
		return c.CreateNoCheck(ctx, config)
	}
	return c.UpdateNoCheck(ctx, config)
}

func (c *networkClient) Update(ctx context.Context, config ConfigNetwork) error {
	if err := config.Validate(); err != nil {
		return err
	}
	return c.UpdateNoCheck(ctx, config)
}

func (c *networkClient) UpdateNoCheck(ctx context.Context, config ConfigNetwork) error {
	return c.api.putRawRetry(ctx, "/nodes/"+config.Node.String()+"/network/"+config.Iface.String(), new(paramsToBody(config.mapToApi(false))), RequestRetryCount)
}

func (c *networkClient) Apply(ctx context.Context, node NodeName) error {
	if err := node.Validate(); err != nil {
		return err
	}
	return c.ApplyNoCheck(ctx, node)
}

func (c *networkClient) ApplyNoCheck(ctx context.Context, node NodeName) error {
	return c.api.putTask(ctx, "/nodes/"+node.String()+"/network", nil)
}

func (c *networkClient) Revert(ctx context.Context, node NodeName) error {
	if err := node.Validate(); err != nil {
		return err
	}
	return c.RevertNoCheck(ctx, node)
}

func (c *networkClient) RevertNoCheck(ctx context.Context, node NodeName) error {
	return c.api.delete(ctx, "/nodes/"+node.String()+"/network")
}

// ConfigNetwork maps go variables to the API parameters of a node network interface.
type ConfigNetwork struct {
	Node  NodeName
	Iface NetworkInterfaceID
	// Type is required by the PVE API on both Create and Update, even though PVE does not support
	// changing the type of an existing interface. When updating, set it to the interface's current
	// type (use Read to look it up if unknown).
	Type NetworkInterfaceType

	Address            *IPv4Address `json:"address,omitempty"`
	Address6           *IPv6Address `json:"address6,omitempty"`
	Autostart          *bool        `json:"autostart,omitempty"`
	BondMode           *string      `json:"bond_mode,omitempty"`
	BondPrimary        *string      `json:"bond-primary,omitempty"`
	BondXmitHashPolicy *string      `json:"bond_xmit_hash_policy,omitempty"`
	BridgePorts        *string      `json:"bridge_ports,omitempty"` // space separated list of interface names
	BridgeVlanAware    *bool        `json:"bridge_vlan_aware,omitempty"`
	CIDR               *IPv4CIDR    `json:"cidr,omitempty"`
	CIDR6              *IPv6CIDR    `json:"cidr6,omitempty"`
	Comments           *string      `json:"comments,omitempty"`
	Comments6          *string      `json:"comments6,omitempty"`
	Gateway            *IPv4Address `json:"gateway,omitempty"`
	Gateway6           *IPv6Address `json:"gateway6,omitempty"`
	MTU                *MTU         `json:"mtu,omitempty"`
	Netmask            *string      `json:"netmask,omitempty"`
	Netmask6           *int         `json:"netmask6,omitempty"`
	OVSBonds           *string      `json:"ovs_bonds,omitempty"` // space separated list of interface names
	OVSBridge          *string      `json:"ovs_bridge,omitempty"`
	// For NetworkInterfaceTypeOVSBond the bond mode is not a separate parameter: it is embedded
	// here, e.g. "bond_mode=active-backup" (confirmed against a live node).
	OVSOptions    *string `json:"ovs_options,omitempty"`
	OVSPorts      *string `json:"ovs_ports,omitempty"` // space separated list of interface names
	OVSTag        *int    `json:"ovs_tag,omitempty"`
	Slaves        *string `json:"slaves,omitempty"` // space separated list of interface names
	VlanID        *int    `json:"vlan-id,omitempty"`
	VlanRawDevice *string `json:"vlan-raw-device,omitempty"`
}

const (
	ConfigNetwork_Error_Netmask6Invalid = "netmask6 must be between 0 and 128"
	ConfigNetwork_Error_OVSTagInvalid   = "ovs_tag must be between 0 and 4094"
	ConfigNetwork_Error_VlanIDInvalid   = "vlan-id must be between 0 and 4094"
)

// NewConfigNetworkFromJSON takes in a byte array from a json encoded network
// configuration and stores it in config.
// It returns the newly created config with the passed in configuration stored
// and an error if one occurs unmarshalling the input data.
func NewConfigNetworkFromJSON(input []byte) (config *ConfigNetwork, err error) {
	config = &ConfigNetwork{}
	err = json.Unmarshal(input, config)
	return
}

// Deprecated: use NetworkInterface.Create() instead.
func (config ConfigNetwork) CreateNetwork(ctx context.Context, client *Client) error {
	return client.New().Network.Create(ctx, config)
}

// Deprecated: use NetworkInterface.Update() instead.
func (config ConfigNetwork) UpdateNetwork(ctx context.Context, client *Client) error {
	return client.New().Network.Update(ctx, config)
}

func (config ConfigNetwork) mapToApi(create bool) map[string]any {
	params := map[string]any{}
	var deletions string
	setStr := func(key string, v *string) {
		if v == nil {
			return
		}
		if *v != "" {
			params[key] = *v
		} else if !create {
			deletions = AddToList(deletions, key)
		}
	}
	setInt := func(key string, v *int) {
		if v == nil {
			return
		}
		if *v != 0 {
			params[key] = *v
		} else if !create {
			deletions = AddToList(deletions, key)
		}
	}

	if create {
		params[networkApiKeyIface] = config.Iface.String()
	}
	params[networkApiKeyType] = config.Type.String()

	if config.Address != nil {
		if s := config.Address.String(); s != "" {
			params[networkApiKeyAddress] = s
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyAddress)
		}
	}
	if config.Address6 != nil {
		if s := config.Address6.String(); s != "" {
			params[networkApiKeyAddress6] = s
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyAddress6)
		}
	}
	if config.Autostart != nil {
		params[networkApiKeyAutostart] = *config.Autostart
	}
	setStr(networkApiKeyBondMode, config.BondMode)
	setStr(networkApiKeyBondPrimary, config.BondPrimary)
	setStr(networkApiKeyBondXmitHashPolicy, config.BondXmitHashPolicy)
	setStr(networkApiKeyBridgePorts, config.BridgePorts)
	// PVE enables bridge_vlan_aware even when bridge_vlan_aware=0 is sent on POST/PUT;
	// omit on create and pass delete=bridge_vlan_aware on update to disable it.
	if config.BridgeVlanAware != nil {
		if *config.BridgeVlanAware {
			params[networkApiKeyBridgeVlanAware] = true
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyBridgeVlanAware)
		}
	}
	if config.CIDR != nil {
		if s := config.CIDR.String(); s != "" {
			params[networkApiKeyCIDR] = s
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyCIDR)
		}
	}
	if config.CIDR6 != nil {
		if s := config.CIDR6.String(); s != "" {
			params[networkApiKeyCIDR6] = s
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyCIDR6)
		}
	}
	setStr(networkApiKeyComments, config.Comments)
	setStr(networkApiKeyComments6, config.Comments6)
	if config.Gateway != nil {
		if s := config.Gateway.String(); s != "" {
			params[networkApiKeyGateway] = s
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyGateway)
		}
	}
	if config.Gateway6 != nil {
		if s := config.Gateway6.String(); s != "" {
			params[networkApiKeyGateway6] = s
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyGateway6)
		}
	}
	if config.MTU != nil {
		if *config.MTU != 0 {
			params[networkApiKeyMTU] = config.MTU.String()
		} else if !create {
			deletions = AddToList(deletions, networkApiKeyMTU)
		}
	}
	setStr(networkApiKeyNetmask, config.Netmask)
	setInt(networkApiKeyNetmask6, config.Netmask6)
	setStr(networkApiKeyOVSBonds, config.OVSBonds)
	setStr(networkApiKeyOVSBridge, config.OVSBridge)
	setStr(networkApiKeyOVSOptions, config.OVSOptions)
	setStr(networkApiKeyOVSPorts, config.OVSPorts)
	setInt(networkApiKeyOVSTag, config.OVSTag)
	setStr(networkApiKeySlaves, config.Slaves)
	setInt(networkApiKeyVlanID, config.VlanID)
	setStr(networkApiKeyVlanRawDevice, config.VlanRawDevice)

	if !create && deletions != "" {
		params[networkApiKeyDelete] = deletions
	}
	return params
}

func (config ConfigNetwork) Validate() error {
	if err := config.Node.Validate(); err != nil {
		return err
	}
	if err := config.Iface.Validate(); err != nil {
		return err
	}
	if err := config.Type.Validate(); err != nil {
		return err
	}
	// Confirmed against a live node: both Linux and OVS bonds must be named bondN, any other
	// name is rejected by PVE with a confusing "not defined as OVS port/bond" style error.
	if config.Type == NetworkInterfaceTypeBond || config.Type == NetworkInterfaceTypeOVSBond {
		if !regexBondInterfaceID.MatchString(config.Iface.String()) {
			return errors.New(NetworkInterfaceID_Error_BondName)
		}
	}
	if config.Address != nil {
		if err := config.Address.Validate(); err != nil {
			return err
		}
	}
	if config.Address6 != nil {
		if err := config.Address6.Validate(); err != nil {
			return err
		}
	}
	if config.CIDR != nil {
		if err := config.CIDR.Validate(); err != nil {
			return err
		}
	}
	if config.CIDR6 != nil {
		if err := config.CIDR6.Validate(); err != nil {
			return err
		}
	}
	if config.Gateway != nil {
		if err := config.Gateway.Validate(); err != nil {
			return err
		}
	}
	if config.Gateway6 != nil {
		if err := config.Gateway6.Validate(); err != nil {
			return err
		}
	}
	if config.MTU != nil {
		if err := config.MTU.Validate(); err != nil {
			return err
		}
	}
	if config.Netmask6 != nil && (*config.Netmask6 < 0 || *config.Netmask6 > 128) {
		return errors.New(ConfigNetwork_Error_Netmask6Invalid)
	}
	if config.OVSTag != nil && (*config.OVSTag < 0 || *config.OVSTag > 4094) {
		return errors.New(ConfigNetwork_Error_OVSTagInvalid)
	}
	if config.VlanID != nil && (*config.VlanID < 0 || *config.VlanID > 4094) {
		return errors.New(ConfigNetwork_Error_VlanIDInvalid)
	}
	return nil
}

type (
	// RawConfigNetwork is the response of a single network interface as returned by the API.
	RawConfigNetwork interface {
		Get() ConfigNetwork
		GetAddress() *IPv4Address
		GetAddress6() *IPv6Address
		GetAutostart() bool
		GetBondMode() *string
		GetBondPrimary() *string
		GetBondXmitHashPolicy() *string
		GetBridgePorts() *string
		GetBridgeVlanAware() bool
		GetCIDR() *IPv4CIDR
		GetCIDR6() *IPv6CIDR
		GetComments() *string
		GetComments6() *string
		GetGateway() *IPv4Address
		GetGateway6() *IPv6Address
		GetIface() NetworkInterfaceID
		GetMTU() *MTU
		GetNetmask() *string
		GetNetmask6() *int
		GetNode() NodeName
		GetOVSBonds() *string
		GetOVSBridge() *string
		GetOVSOptions() *string
		GetOVSPorts() *string
		GetOVSTag() *int
		GetSlaves() *string
		GetType() NetworkInterfaceType
		GetVlanID() *int
		GetVlanRawDevice() *string
	}
	rawConfigNetwork struct {
		_     noCopy.True
		a     map[string]any
		node  NodeName
		iface NetworkInterfaceID
	}
)

var _ RawConfigNetwork = (*rawConfigNetwork)(nil)

func (raw *rawConfigNetwork) Get() ConfigNetwork {
	if raw == nil {
		return ConfigNetwork{}
	}
	return ConfigNetwork{
		Node:               raw.GetNode(),
		Iface:              raw.GetIface(),
		Type:               raw.GetType(),
		Address:            raw.GetAddress(),
		Address6:           raw.GetAddress6(),
		Autostart:          util.Pointer(raw.GetAutostart()),
		BondMode:           raw.GetBondMode(),
		BondPrimary:        raw.GetBondPrimary(),
		BondXmitHashPolicy: raw.GetBondXmitHashPolicy(),
		BridgePorts:        raw.GetBridgePorts(),
		BridgeVlanAware:    util.Pointer(raw.GetBridgeVlanAware()),
		CIDR:               raw.GetCIDR(),
		CIDR6:              raw.GetCIDR6(),
		Comments:           raw.GetComments(),
		Comments6:          raw.GetComments6(),
		Gateway:            raw.GetGateway(),
		Gateway6:           raw.GetGateway6(),
		MTU:                raw.GetMTU(),
		Netmask:            raw.GetNetmask(),
		Netmask6:           raw.GetNetmask6(),
		OVSBonds:           raw.GetOVSBonds(),
		OVSBridge:          raw.GetOVSBridge(),
		OVSOptions:         raw.GetOVSOptions(),
		OVSPorts:           raw.GetOVSPorts(),
		OVSTag:             raw.GetOVSTag(),
		Slaves:             raw.GetSlaves(),
		VlanID:             raw.GetVlanID(),
		VlanRawDevice:      raw.GetVlanRawDevice(),
	}
}

func (raw *rawConfigNetwork) getString(key string) (string, bool) {
	if raw == nil {
		return "", false
	}
	v, ok := raw.a[key].(string)
	return v, ok
}

func (raw *rawConfigNetwork) GetAddress() *IPv4Address {
	if v, ok := raw.getString(networkApiKeyAddress); ok {
		return util.Pointer(IPv4Address(v))
	}
	return nil
}

func (raw *rawConfigNetwork) GetAddress6() *IPv6Address {
	if v, ok := raw.getString(networkApiKeyAddress6); ok {
		return util.Pointer(IPv6Address(v))
	}
	return nil
}

func (raw *rawConfigNetwork) GetAutostart() bool {
	if raw == nil {
		return false
	}
	if v, isSet := raw.a[networkApiKeyAutostart]; isSet {
		enabled, _ := parse.Bool(v)
		return enabled
	}
	return false
}

func (raw *rawConfigNetwork) GetBondMode() *string {
	if v, ok := raw.getString(networkApiKeyBondMode); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetBondPrimary() *string {
	if v, ok := raw.getString(networkApiKeyBondPrimary); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetBondXmitHashPolicy() *string {
	if v, ok := raw.getString(networkApiKeyBondXmitHashPolicy); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetBridgePorts() *string {
	if v, ok := raw.getString(networkApiKeyBridgePorts); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetBridgeVlanAware() bool {
	if raw == nil {
		return false
	}
	if v, isSet := raw.a[networkApiKeyBridgeVlanAware]; isSet {
		enabled, _ := parse.Bool(v)
		return enabled
	}
	return false
}

func (raw *rawConfigNetwork) GetCIDR() *IPv4CIDR {
	if v, ok := raw.getString(networkApiKeyCIDR); ok {
		return util.Pointer(IPv4CIDR(v))
	}
	return nil
}

func (raw *rawConfigNetwork) GetCIDR6() *IPv6CIDR {
	if v, ok := raw.getString(networkApiKeyCIDR6); ok {
		return util.Pointer(IPv6CIDR(v))
	}
	return nil
}

// PVE stores comments with a trailing newline; trimmed here so round-tripping a value through
// Update produces the same string the caller set (confirmed against a live node).
func (raw *rawConfigNetwork) GetComments() *string {
	if v, ok := raw.getString(networkApiKeyComments); ok {
		return util.Pointer(strings.TrimRight(v, "\n"))
	}
	return nil
}

func (raw *rawConfigNetwork) GetComments6() *string {
	if v, ok := raw.getString(networkApiKeyComments6); ok {
		return util.Pointer(strings.TrimRight(v, "\n"))
	}
	return nil
}

func (raw *rawConfigNetwork) GetGateway() *IPv4Address {
	if v, ok := raw.getString(networkApiKeyGateway); ok {
		return util.Pointer(IPv4Address(v))
	}
	return nil
}

func (raw *rawConfigNetwork) GetGateway6() *IPv6Address {
	if v, ok := raw.getString(networkApiKeyGateway6); ok {
		return util.Pointer(IPv6Address(v))
	}
	return nil
}

func (raw *rawConfigNetwork) GetIface() NetworkInterfaceID {
	if raw == nil {
		return ""
	}
	if raw.iface != "" {
		return raw.iface
	}
	if v, ok := raw.getString(networkApiKeyIface); ok {
		return NetworkInterfaceID(v)
	}
	return ""
}

func (raw *rawConfigNetwork) GetMTU() *MTU {
	if raw == nil {
		return nil
	}
	if v, isSet := raw.a[networkApiKeyMTU]; isSet {
		if mtu, err := parse.Int(v); err == nil && mtu >= 0 && mtu <= math.MaxUint16 {
			return util.Pointer(MTU(mtu))
		}
	}
	return nil
}

func (raw *rawConfigNetwork) GetNetmask() *string {
	if v, ok := raw.getString(networkApiKeyNetmask); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetNetmask6() *int {
	if raw == nil {
		return nil
	}
	if v, isSet := raw.a[networkApiKeyNetmask6]; isSet {
		if netmask, err := parse.Int(v); err == nil {
			return util.Pointer(netmask)
		}
	}
	return nil
}

func (raw *rawConfigNetwork) GetNode() NodeName {
	if raw == nil {
		return ""
	}
	return raw.node
}

func (raw *rawConfigNetwork) GetOVSBonds() *string {
	if v, ok := raw.getString(networkApiKeyOVSBonds); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetOVSBridge() *string {
	if v, ok := raw.getString(networkApiKeyOVSBridge); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetOVSOptions() *string {
	if v, ok := raw.getString(networkApiKeyOVSOptions); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetOVSPorts() *string {
	if v, ok := raw.getString(networkApiKeyOVSPorts); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetOVSTag() *int {
	if raw == nil {
		return nil
	}
	if v, isSet := raw.a[networkApiKeyOVSTag]; isSet {
		if tag, err := parse.Int(v); err == nil {
			return util.Pointer(tag)
		}
	}
	return nil
}

func (raw *rawConfigNetwork) GetSlaves() *string {
	if v, ok := raw.getString(networkApiKeySlaves); ok {
		return util.Pointer(v)
	}
	return nil
}

func (raw *rawConfigNetwork) GetType() NetworkInterfaceType {
	if v, ok := raw.getString(networkApiKeyType); ok {
		return NetworkInterfaceType(v)
	}
	return ""
}

func (raw *rawConfigNetwork) GetVlanID() *int {
	if raw == nil {
		return nil
	}
	if v, isSet := raw.a[networkApiKeyVlanID]; isSet {
		if id, err := parse.Int(v); err == nil {
			return util.Pointer(id)
		}
	}
	return nil
}

func (raw *rawConfigNetwork) GetVlanRawDevice() *string {
	if v, ok := raw.getString(networkApiKeyVlanRawDevice); ok {
		return util.Pointer(v)
	}
	return nil
}

type (
	// RawNetworkInterfaces is the response of the network interface list of a node as returned by the API.
	RawNetworkInterfaces interface {
		AsArray() []RawConfigNetwork
		AsMap() map[NetworkInterfaceID]RawConfigNetwork
		Iter() iter.Seq[RawConfigNetwork]
		Len() int
	}
	rawNetworkInterfaces struct {
		_    noCopy.True
		a    []any
		node NodeName
	}
)

var _ RawNetworkInterfaces = (*rawNetworkInterfaces)(nil)

func (raw *rawNetworkInterfaces) AsArray() []RawConfigNetwork {
	if raw == nil {
		return nil
	}
	interfaces := make([]RawConfigNetwork, 0, len(raw.a))
	for i := range raw.a {
		if m, ok := raw.a[i].(map[string]any); ok {
			interfaces = append(interfaces, &rawConfigNetwork{a: m, node: raw.node})
		}
	}
	return interfaces
}

func (raw *rawNetworkInterfaces) AsMap() map[NetworkInterfaceID]RawConfigNetwork {
	if raw == nil {
		return nil
	}
	interfaces := make(map[NetworkInterfaceID]RawConfigNetwork, len(raw.a))
	for i := range raw.a {
		if m, ok := raw.a[i].(map[string]any); ok {
			r := &rawConfigNetwork{a: m, node: raw.node}
			interfaces[r.GetIface()] = r
		}
	}
	return interfaces
}

func (raw *rawNetworkInterfaces) Iter() iter.Seq[RawConfigNetwork] {
	return func(yield func(RawConfigNetwork) bool) {
		if raw == nil {
			return
		}
		for i := range raw.a {
			if m, ok := raw.a[i].(map[string]any); ok {
				if !yield(&rawConfigNetwork{a: m, node: raw.node}) {
					return
				}
			}
		}
	}
}

func (raw *rawNetworkInterfaces) Len() int {
	if raw == nil {
		return 0
	}
	return len(raw.a)
}

// NetworkInterfaceID is the name of a network interface, e.g. "vmbr0", "eth0", "bond0" or "eth0.100".
type NetworkInterfaceID string

const (
	NetworkInterfaceID_Error_BondName string = "bond interfaces (Linux or OVS) must be named bondN, e.g. bond0"
	NetworkInterfaceID_Error_Empty    string = "network interface name cannot be empty"
	NetworkInterfaceID_Error_Illegal  string = "network interface name may only contain the following characters: a-z, A-Z, 0-9, hyphen (-), underscore (_) and period (.)"
	NetworkInterfaceID_Error_Length   string = "network interface name must be at most 15 characters long"
)

var (
	regexNetworkInterfaceID = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	regexBondInterfaceID    = regexp.MustCompile(`^bond[0-9]+$`)
)

func (id NetworkInterfaceID) String() string { return string(id) }

// Validate enforces the Linux IFNAMSIZ limit (15 usable characters) shared by every interface kind PVE manages.
func (id NetworkInterfaceID) Validate() error {
	if id == "" {
		return errors.New(NetworkInterfaceID_Error_Empty)
	}
	if len(id) > 15 {
		return errors.New(NetworkInterfaceID_Error_Length)
	}
	if id == "." || id == ".." || !regexNetworkInterfaceID.MatchString(string(id)) {
		return errors.New(NetworkInterfaceID_Error_Illegal)
	}
	return nil
}

// NetworkInterfaceType is the type of a network interface as used by the PVE API.
type NetworkInterfaceType string

const (
	NetworkInterfaceTypeAlias      NetworkInterfaceType = "alias"
	NetworkInterfaceTypeBond       NetworkInterfaceType = "bond"
	NetworkInterfaceTypeBridge     NetworkInterfaceType = "bridge"
	NetworkInterfaceTypeEth        NetworkInterfaceType = "eth"
	NetworkInterfaceTypeOVSBond    NetworkInterfaceType = "OVSBond"
	NetworkInterfaceTypeOVSBridge  NetworkInterfaceType = "OVSBridge"
	NetworkInterfaceTypeOVSIntPort NetworkInterfaceType = "OVSIntPort"
	NetworkInterfaceTypeOVSPort    NetworkInterfaceType = "OVSPort"
	NetworkInterfaceTypeVlan       NetworkInterfaceType = "vlan"
)

const NetworkInterfaceType_Error_Invalid string = "network interface type is invalid"

func (t NetworkInterfaceType) String() string { return string(t) }

func (t NetworkInterfaceType) Validate() error {
	switch t {
	case NetworkInterfaceTypeAlias, NetworkInterfaceTypeBond, NetworkInterfaceTypeBridge, NetworkInterfaceTypeEth,
		NetworkInterfaceTypeOVSBond, NetworkInterfaceTypeOVSBridge, NetworkInterfaceTypeOVSIntPort, NetworkInterfaceTypeOVSPort,
		NetworkInterfaceTypeVlan:
		return nil
	}
	return errors.New(NetworkInterfaceType_Error_Invalid)
}

// networkInterfaceNotFound reports whether err is the API's response to an operation on an iface
// that does not exist on the node, e.g. `{"errors":{"iface":"interface does not exist"}}`.
// Confirmed against a live PVE node: the top level message is the generic
// "Parameter verification failed.", the detail lives under Errors["iface"].
func networkInterfaceNotFound(err error) bool {
	apiErr, ok := err.(*ApiError)
	if !ok {
		return false
	}
	v, isSet := apiErr.Errors[networkApiKeyIface]
	if !isSet {
		return false
	}
	msg, ok := v.(string)
	return ok && strings.Contains(msg, "does not exist")
}

const (
	networkApiKeyAddress            string = "address"
	networkApiKeyAddress6           string = "address6"
	networkApiKeyAutostart          string = "autostart"
	networkApiKeyBondMode           string = "bond_mode"
	networkApiKeyBondPrimary        string = "bond-primary"
	networkApiKeyBondXmitHashPolicy string = "bond_xmit_hash_policy"
	networkApiKeyBridgePorts        string = "bridge_ports"
	networkApiKeyBridgeVlanAware    string = "bridge_vlan_aware"
	networkApiKeyCIDR               string = "cidr"
	networkApiKeyCIDR6              string = "cidr6"
	networkApiKeyComments           string = "comments"
	networkApiKeyComments6          string = "comments6"
	networkApiKeyDelete             string = "delete"
	networkApiKeyGateway            string = "gateway"
	networkApiKeyGateway6           string = "gateway6"
	networkApiKeyIface              string = "iface"
	networkApiKeyMTU                string = "mtu"
	networkApiKeyNetmask            string = "netmask"
	networkApiKeyNetmask6           string = "netmask6"
	networkApiKeyOVSBonds           string = "ovs_bonds"
	networkApiKeyOVSBridge          string = "ovs_bridge"
	networkApiKeyOVSOptions         string = "ovs_options"
	networkApiKeyOVSPorts           string = "ovs_ports"
	networkApiKeyOVSTag             string = "ovs_tag"
	networkApiKeySlaves             string = "slaves"
	networkApiKeyType               string = "type"
	networkApiKeyVlanID             string = "vlan-id"
	networkApiKeyVlanRawDevice      string = "vlan-raw-device"
)
