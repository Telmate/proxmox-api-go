package proxmox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Telmate/proxmox-api-go/internal/body"
	"github.com/Telmate/proxmox-api-go/internal/noCopy"
	"github.com/Telmate/proxmox-api-go/internal/util"
)

type (
	QemuGuestInterface interface {
		Clone(context.Context, VmRef, CloneQemuTarget) (*VmRef, error)
		CloneNoCheck(context.Context, VmRef, CloneQemuTarget) (*VmRef, error)

		// VmRef can be set while there was an error, to indicate a guest was created.
		Create(context.Context, ConfigQemu) (*VmRef, error)
		CreateNoCheck(context.Context, ConfigQemu) (*VmRef, error)

		Hibernate(context.Context, VmRef) error
		HibernateNoCheck(context.Context, VmRef) error

		Migrate(ctx context.Context, vmr VmRef, new NodeName, live bool) error
		MigrateNoCheck(ctx context.Context, vmr VmRef, new NodeName, live bool) error

		Pause(context.Context, VmRef) error
		PauseNoCheck(context.Context, VmRef) error

		// Read returns the configuration of the Qemu guest.
		// Including pending changes.
		Read(context.Context, *VmRef) (RawConfigQemu, error)
		ReadNoCheck(context.Context, *VmRef) (RawConfigQemu, error)

		// ReadActive returns the active/running configuration of the Qemu guest.
		// Without pending changes.
		ReadActive(context.Context, *VmRef) (raw RawConfigQemu, pending bool, err error)
		ReadActiveNoCheck(context.Context, *VmRef) (raw RawConfigQemu, pending bool, err error)

		Resume(context.Context, VmRef) error
		ResumeNoCheck(context.Context, VmRef) error

		// When allowRestart is false an error is return if the update requires a reboot or shutdown.
		Update(ctx context.Context, vmr VmRef, allowRestart bool, allowForceStop bool, config ConfigQemu) error
		UpdateNoCheck(ctx context.Context, vmr VmRef, allowRestart bool, allowForceStop bool, config ConfigQemu) error
	}

	qemuGuestClient struct {
		_         noCopy.True
		api       *clientAPI
		oldClient *Client
	}
)

var _ QemuGuestInterface = (*qemuGuestClient)(nil)

func (c *qemuGuestClient) Clone(ctx context.Context, vmr VmRef, config CloneQemuTarget) (*VmRef, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()
	if _, err := ref.checkQemu(ctx, c.api); err != nil {
		return nil, err
	}
	return c.CloneNoCheck(ctx, ref.legacy(), config)
}

func (c *qemuGuestClient) CloneNoCheck(ctx context.Context, vmr VmRef, config CloneQemuTarget) (*VmRef, error) {
	return QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize().cloneQemu(ctx, config, c.oldClient, c.api)
}

func (c *qemuGuestClient) Create(ctx context.Context, config ConfigQemu) (*VmRef, error) {
	client := c.oldClient
	version, err := client.Version(ctx)
	if err != nil {
		return nil, err
	}
	if err = config.Validate(nil, version); err != nil {
		return nil, err
	}

	var vmr *VmRef
	vmr, err = config.create(ctx, client, c.api, version)
	if err != nil {
		return nil, err
	}

	if err = client.insertCachedPermission(ctx, permissionPath(permissionCategory_GuestPath)+"/"+permissionPath(vmr.vmId.String())); err != nil {
		return nil, err
	}
	return vmr, nil
}

func (c *qemuGuestClient) CreateNoCheck(ctx context.Context, config ConfigQemu) (*VmRef, error) {
	client := c.oldClient
	version, err := client.Version(ctx)
	if err != nil {
		return nil, err
	}
	return config.create(ctx, client, c.api, version)
}

func (c *qemuGuestClient) Hibernate(ctx context.Context, vmr VmRef) error {
	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()
	_, err := ref.checkQemu(ctx, c.api)
	if err != nil {
		return err
	}
	return c.HibernateNoCheck(ctx, ref.legacy())
}

func (c *qemuGuestClient) HibernateNoCheck(ctx context.Context, vmr VmRef) error {
	return QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize().qemuHibernate(ctx, c.api)
}

func (c *qemuGuestClient) Migrate(ctx context.Context, vmr VmRef, new NodeName, live bool) error {
	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()
	if _, err := ref.checkQemu(ctx, c.api); err != nil {
		return err
	}
	return c.MigrateNoCheck(ctx, ref.legacy(), new, live)
}

func (c *qemuGuestClient) MigrateNoCheck(ctx context.Context, vmr VmRef, new NodeName, live bool) error {
	return QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize().migrate(ctx, c.api, new, live)
}

func (c *qemuGuestClient) Pause(ctx context.Context, vmr VmRef) error {
	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()
	_, err := ref.checkQemu(ctx, c.api)
	if err != nil {
		return err
	}
	return c.PauseNoCheck(ctx, ref.legacy())
}

func (c *qemuGuestClient) PauseNoCheck(ctx context.Context, vmr VmRef) error {
	return QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize().qemuPause(ctx, c.api)
}

func (c *qemuGuestClient) Read(ctx context.Context, vmr *VmRef) (RawConfigQemu, error) {
	return c.ReadNoCheck(ctx, vmr)
}

func (c *qemuGuestClient) ReadNoCheck(ctx context.Context, vmr *VmRef) (RawConfigQemu, error) {
	// TODO change this once VmRef is fully phased out
	if err := c.oldClient.CheckVmRef(ctx, vmr); err != nil {
		return nil, err
	}
	return guestGetQemuConfig(ctx, vmr, c.oldClient, c.api)
}

func (c *qemuGuestClient) ReadActive(ctx context.Context, vmr *VmRef) (RawConfigQemu, bool, error) {
	return c.ReadActiveNoCheck(ctx, vmr)
}

func (c *qemuGuestClient) ReadActiveNoCheck(ctx context.Context, vmr *VmRef) (RawConfigQemu, bool, error) {
	// TODO change this once VmRef is fully phased out
	if err := c.oldClient.CheckVmRef(ctx, vmr); err != nil {
		return nil, false, err
	}
	return guestGetActiveRawQemuConfig_Unsafe(ctx, vmr, c.api)
}

func (c *qemuGuestClient) Resume(ctx context.Context, vmr VmRef) error {
	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()
	_, err := ref.checkQemu(ctx, c.api)
	if err != nil {
		return err
	}
	return c.ResumeNoCheck(ctx, ref.legacy())
}

func (c *qemuGuestClient) ResumeNoCheck(ctx context.Context, vmr VmRef) error {
	return QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize().qemuResume(ctx, c.api)
}

func (c *qemuGuestClient) Update(
	ctx context.Context, vmr VmRef,
	allowRestart bool, allowForceStop bool,
	config ConfigQemu,
) (err error) {
	vmr.vmType = GuestQemu
	config.ID = &vmr.vmId

	client := c.oldClient

	var rawConfig *rawConfigQemu
	if rawConfig, err = guestGetQemuConfig(ctx, &vmr, client, c.api); err != nil {
		return
	}

	currentLegacy, err := rawConfig.Get(vmr) // LEGACY we shouldn't need full config as we can grab this from the raw config as needed.
	if err != nil {
		return
	}
	var version Version
	if version, err = client.Version(ctx); err != nil {
		return
	}
	if err = config.Validate(currentLegacy, version); err != nil {
		return
	}
	_, err = config.updateNoCheck(ctx, c.api, version, client, allowRestart, &vmr, currentLegacy, configQemuUpdate{raw: rawConfig})
	return
}

func (c *qemuGuestClient) UpdateNoCheck(
	ctx context.Context, vmr VmRef,
	allowRestart bool, allowForceStop bool,
	config ConfigQemu,
) (err error) {
	vmr.vmType = GuestQemu
	config.ID = &vmr.vmId

	client := c.oldClient

	var rawConfig *rawConfigQemu
	if rawConfig, err = guestGetQemuConfig(ctx, &vmr, client, c.api); err != nil {
		return
	}

	currentLegacy, err := rawConfig.Get(vmr) // LEGACY we shouldn't need full config as we can grab this from the raw config as needed.
	if err != nil {
		return
	}

	var version Version
	if version, err = client.Version(ctx); err != nil {
		return
	}

	config.updateNoCheck(ctx, c.api, version, client, allowRestart, &vmr, currentLegacy, configQemuUpdate{})

	return
}

// Currently ZFS local, LVM, Ceph RBD, CephFS, Directory and virtio-scsi-pci are considered.
// Other formats are not verified, but could be added if they're needed.
// const rxStorageTypes = `(zfspool|lvm|rbd|cephfs|dir|virtio-scsi-pci)`

type (
	// TODO phase this out
	QemuDevices map[int]map[string]interface{}
	// TODO phase this out
	QemuDevice map[string]interface{}
	// TODO phase this out
	QemuDeviceParam []string
)

// ConfigQemu - Proxmox API QEMU options
type ConfigQemu struct {
	// Deprecated: use Disks.Ide.Disk_2.CdRom.Iso instead.
	Iso              *IsoFile              `json:"iso,omitempty"`  // Same as Disks.Ide.Disk_2.CdRom.Iso
	ID               *GuestID              `json:"id,omitempty"`   // Required for creation, cannot be changed
	Node             *NodeName             `json:"node,omitempty"` // Required for creation
	Agent            *QemuGuestAgent       `json:"agent,omitempty"`
	Architecture     *QemuCpuArchitecture  `json:"architecture,omitempty"` // only used during creation
	Args             string                `json:"args,omitempty"`
	Bios             string                `json:"bios,omitempty"`
	Boot             *BootOrder            `json:"boot,omitempty"`     // Never nil when returned
	BootDisk         string                `json:"bootdisk,omitempty"` // TODO discuss deprecation? Only returned as it's deprecated in the proxmox api
	CPU              *QemuCPU              `json:"cpu,omitempty"`      // never nil when returned
	CloudInit        *CloudInit            `json:"cloudinit,omitempty"`
	Description      *string               `json:"description,omitempty"` // never nil when returned
	Disks            *QemuStorages         `json:"disks,omitempty"`
	EfiDisk          *EfiDisk              `json:"efidisk,omitempty"`
	HaGroup          string                `json:"hagroup,omitempty"`
	HaState          string                `json:"hastate,omitempty"` // TODO should be custom type with enum
	Hookscript       string                `json:"hookscript,omitempty"`
	HotPlug          *HotPlug              `json:"hotplug,omitempty"`   // Never nil when returned
	LinkedID         *GuestID              `json:"linked_id,omitempty"` // Only returned setting it has no effect
	Machine          string                `json:"machine,omitempty"`   // TODO should be custom type with enum
	Memory           *QemuMemory           `json:"memory,omitempty"`
	Name             *GuestName            `json:"name,omitempty"` // never nil when returned
	Networks         QemuNetworkInterfaces `json:"networks,omitempty"`
	Pool             *PoolName             `json:"pool,omitempty"`
	Protection       *bool                 `json:"protection,omitempty"` // never nil when returned
	QemuKVM          *bool                 `json:"kvm,omitempty"`
	QemuOs           string                `json:"ostype,omitempty"`
	PciDevices       QemuPciDevices        `json:"pci_devices,omitempty"`
	QemuPxe          bool                  `json:"pxe,omitempty"`
	QemuUnusedDisks  QemuDevices           `json:"unused,omitempty"` // TODO should be a struct
	USBs             QemuUSBs              `json:"usbs,omitempty"`
	QemuVga          QemuDevice            `json:"vga,omitempty"`    // TODO should be a struct
	Scsihw           string                `json:"scsihw,omitempty"` // TODO should be custom type with enum
	Serials          SerialInterfaces      `json:"serials,omitempty"`
	Smbios1          string                `json:"smbios1,omitempty"`            // TODO should be custom type with enum?
	StartAtNodeBoot  *bool                 `json:"start_at_node_boot,omitempty"` // Never nil when returned
	StartupShutdown  *StartupAndShutdown   `json:"startup_shutdown,omitempty"`
	State            *PowerState           `json:"state,omitempty"`   // Never returned
	Storage          string                `json:"storage,omitempty"` // this value is only used when doing a full clone and is never returned
	TPM              *TpmState             `json:"tpm,omitempty"`
	Tablet           *bool                 `json:"tablet,omitempty"` // never nil when returned
	Tags             *Tags                 `json:"tags,omitempty"`   // Never nil when returned
	Watchdog         *Watchdog             `json:"watchdog,omitempty"`
	RandomnessDevice *VirtIoRNG            `json:"randomness_device,omitempty"`
	// Deprecated: use clone function instead.
	FullClone *int `json:"fullclone,omitempty"`
	// Deprecated: use Disks *QemuStorages instead.
	QemuDisks QemuDevices `json:"disk,omitempty"`
	// Deprecated: use Iso *IsoFile instead.
	QemuIso string `json:"qemuiso,omitempty"`
}

const (
	ConfigQemu_Error_UnableToUpdateWithoutReboot string = "unable to update vm without rebooting"
	ConfigQemu_Error_CpuRequired                 string = "cpu is required during creation"
	ConfigQemu_Error_MemoryRequired              string = "memory is required during creation"
	ConfigQemu_Error_NodeRequired                string = "node is required during creation"
)

// Deprecated: use QemuGuestInterface.Create() instead.
// Create - Tell Proxmox API to make the VM
func (config ConfigQemu) Create(ctx context.Context, client *Client) (*VmRef, error) {
	return client.New().QemuGuest.Create(ctx, config)
}

func (config ConfigQemu) create(ctx context.Context, client *Client, ca *clientAPI, version Version) (*VmRef, error) {
	var disksToResize []qemuDiskResize
	if config.Disks != nil {
		disksToResize = config.Disks.selectInitialResize(nil)
	}
	params, body := config.mapToApiCreate(version, len(disksToResize) > 0)
	// pool field unsupported by /nodes/%s/vms/%d/config used by update (currentConfig != nil).
	// To be able to create directly in a configured pool, add pool to mapped params from ConfigQemu, before creating VM
	var pool PoolName
	if config.Pool != nil && *config.Pool != "" {
		params["pool"] = *config.Pool
		pool = *config.Pool
	}
	var id GuestID
	var node NodeName
	if config.Node != nil {
		node = *config.Node
	}
	url := "/nodes/" + node.String() + "/qemu"
	var err error
	if config.ID == nil {
		id, err = guestCreateLoop_Unsafe(ctx, "vmid", url, params, body, client, ca)
		if err != nil {
			return nil, err
		}
	} else {
		id = *config.ID
		params["vmid"] = int(id)
		if err = ca.postTask(ctx, url, combineParamsAndBody(params, body)); err != nil {
			return nil, err
		}
	}

	vmr := &VmRef{
		node:   node,
		vmId:   id,
		pool:   pool,
		vmType: GuestQemu,
	}
	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()
	if len(disksToResize) > 0 {
		if err = resizeDisks(ctx, ref, ca, disksToResize); err != nil {
			return vmr, err
		}
	}
	if config.State != nil && *config.State == PowerStateRunning && len(disksToResize) > 0 {
		if err = ref.start(ctx, ca); err != nil {
			return vmr, err
		}
	}
	_, err = client.UpdateVMHA(ctx, vmr, config.HaState, config.HaGroup)
	return vmr, err
}

// TODO this should not be done here, but should be done in the unmarshaling of each respective field
func (config *ConfigQemu) defaults() {
	if config == nil {
		return
	}
	if config.Bios == "" {
		config.Bios = "seabios"
	}
	if config.QemuKVM == nil {
		config.QemuKVM = util.Pointer(true)
	}
	if config.QemuOs == "" {
		config.QemuOs = "other"
	}
	if config.QemuUnusedDisks == nil {
		config.QemuUnusedDisks = QemuDevices{}
	}
	if config.QemuVga == nil {
		config.QemuVga = QemuDevice{}
	}
	if config.Scsihw == "" {
		config.Scsihw = "lsi"
	}
}

func (config *ConfigQemu) mapToAPI(currentConfig ConfigQemu, version Version) (params map[string]interface{}) {
	// TODO check if cloudInit settings changed, they require a reboot to take effect.
	var itemsToDelete string

	params = map[string]any{}

	if config.Args != "" {
		params["args"] = config.Args
	}
	if config.Agent != nil {
		params[qemuApiKeyGuestAgent] = config.Agent.mapToAPI(currentConfig.Agent)
	}
	if config.Bios != "" {
		params["bios"] = config.Bios
	}
	if config.Hookscript != "" {
		params["hookscript"] = config.Hookscript
	}
	if config.QemuKVM != nil {
		params["kvm"] = *config.QemuKVM
	}
	if config.Machine != "" {
		params["machine"] = config.Machine
	}
	if config.Name != nil {
		if currentConfig.Name == nil || *config.Name != *currentConfig.Name {
			params[qemuApiKeyName] = config.Name.String()
		}
	}
	if config.Protection != nil {
		params["protection"] = *config.Protection
	}
	if config.QemuOs != "" {
		params["ostype"] = config.QemuOs
	}
	if config.Scsihw != "" {
		params["scsihw"] = config.Scsihw
	}
	if config.StartAtNodeBoot != nil {
		if currentConfig.StartAtNodeBoot != nil {
			itemsToDelete += startAtNodeBootMapToApiUpdate(params, *config.StartAtNodeBoot, *currentConfig.StartAtNodeBoot)
		} else {
			startAtNodeBootMapToApiCreate(params, *config.StartAtNodeBoot)
		}
	}
	if config.StartupShutdown != nil {
		if currentConfig.StartupShutdown != nil {
			itemsToDelete += config.StartupShutdown.mapToApiUpdate(currentConfig.StartupShutdown, params)
		} else {
			config.StartupShutdown.mapToApiCreate(params)
		}
	}
	if config.Tablet != nil {
		params[qemuApiKeyTablet] = *config.Tablet
	}
	if config.Smbios1 != "" {
		params["smbios1"] = config.Smbios1
	}
	if config.TPM != nil {
		if delete := config.TPM.mapToApi(params, currentConfig.TPM); delete != "" {
			itemsToDelete = AddToList(itemsToDelete, delete)
		}
	}

	if config.Iso != nil {
		if config.Disks == nil {
			config.Disks = &QemuStorages{}
		}
		if config.Disks.Ide == nil {
			config.Disks.Ide = &QemuIdeDisks{}
		}
		if config.Disks.Ide.Disk_2 == nil {
			config.Disks.Ide.Disk_2 = &QemuIdeStorage{}
		}
		if config.Disks.Ide.Disk_2.CdRom == nil {
			config.Disks.Ide.Disk_2.CdRom = &QemuCdRom{Iso: config.Iso}
		}
	}

	if config.CloudInit != nil {
		itemsToDelete += config.CloudInit.mapToAPI(currentConfig.CloudInit, params, version)
	}
	if config.Memory != nil {
		itemsToDelete += config.Memory.mapToAPI(currentConfig.Memory, params)
	}
	if config.Serials != nil {
		itemsToDelete += config.Serials.mapToAPI(currentConfig.Serials, params)
	}

	if config.RandomnessDevice != nil {
		if currentConfig.RandomnessDevice != nil {
			itemsToDelete += config.RandomnessDevice.mapToAPIUpdateUnsafe(currentConfig.RandomnessDevice, params)
		} else {
			config.RandomnessDevice.mapToAPICreate(params)
		}
	}

	// Create vga config.
	vgaParam := QemuDeviceParam{}
	vgaParam = vgaParam.createDeviceParam(config.QemuVga, nil)
	if len(vgaParam) > 0 {
		params["vga"] = strings.Join(vgaParam, ",")
	}

	if itemsToDelete != "" {
		params["delete"] = strings.TrimPrefix(itemsToDelete, ",")
	}
	return
}

func (config ConfigQemu) mapToApiCreate(version Version, resizeDisks bool) (map[string]any, *[]byte) {
	params := config.mapToAPI(ConfigQemu{}, version)
	builder := strings.Builder{}
	bPtr := &builder
	if config.Architecture != nil {
		builder.WriteString("&" + qemuApiKeyArchitecture + "=")
		builder.WriteString(config.Architecture.String())
	}
	if config.Boot != nil {
		builder.WriteString("&" + qemuApiKeyBoot + "=")
		if len(*config.Boot) > 0 {
			builder.WriteString("order" + equal)
			builder.WriteString(config.Boot.mapToApi())
		}
	}
	if config.CPU != nil {
		config.CPU.mapToApiCreate(version, bPtr)
	}
	if config.Description != nil && *config.Description != "" {
		builder.WriteString("&" + qemuApiKeyDescription + "=")
		builder.WriteString(body.Escape(*config.Description))
	}
	if config.Disks != nil {
		config.Disks.mapToApiCreate(params)
	}
	if config.EfiDisk != nil {
		config.EfiDisk.mapToApiCreate(bPtr)
	}
	if config.HotPlug != nil {
		config.HotPlug.mapToApiCreate(bPtr)
	}
	if len(config.Networks) != 0 {
		config.Networks.mapToApiCreate(bPtr)
	}
	if len(config.PciDevices) != 0 {
		config.PciDevices.mapToApiCreate(bPtr)
	}
	if config.State != nil && *config.State == PowerStateRunning && !resizeDisks {
		builder.WriteString("&start=1")
	}
	if config.Tags != nil {
		if v := config.Tags.mapToApiCreateLower(); v != "" {
			builder.WriteString("&" + guestApiKeyTags + "=")
			builder.WriteString(v)
		}
	}
	if config.USBs != nil {
		config.USBs.mapToApiCreate(bPtr)
	}
	if config.Watchdog != nil && !config.Watchdog.Delete {
		config.Watchdog.mapToApiCreate(bPtr)
	}
	if len(params) == 0 {
		params = nil
	}
	if builder.Len() > 0 {
		return params, new(bytes.NewBufferString(builder.String()[1:]).Bytes())
	}
	return params, nil
}

func (config ConfigQemu) mapToApiUpdate(currentLegacy *ConfigQemu, current configQemuUpdate, version Version) (map[string]any, *[]byte) {
	params := config.mapToAPI(*currentLegacy, version)
	builder := strings.Builder{}
	bPtr := &builder
	delete := strings.Builder{}
	deletePtr := &delete
	if config.Boot != nil {
		config.Boot.mapToApiUpdate(*currentLegacy.Boot, bPtr)
	}
	if config.CPU != nil {
		config.CPU.mapToApiUpdate(*currentLegacy.CPU, version, bPtr, deletePtr)
	}
	if config.Description != nil {
		if *config.Description != current.raw.GetDescription() {
			builder.WriteString("&" + qemuApiKeyDescription + "=")
			builder.WriteString(body.Escape(*config.Description))
		}
	}
	if config.Disks != nil {
		if current.disks != nil { // Update
			config.Disks.mapToApiUpdate(*current.disks, params, deletePtr)
		} else { // Create
			config.Disks.mapToApiCreate(params)
		}
	}
	if config.EfiDisk != nil {
		if current.efiDisk != nil {
			config.EfiDisk.mapToApiUpdate(current.efiDisk, bPtr, deletePtr)
		} else {
			config.EfiDisk.mapToApiCreate(bPtr)
		}
	}
	if config.HotPlug != nil {
		config.HotPlug.mapToApiUpdate(currentLegacy.HotPlug, bPtr)
	}
	if len(config.Networks) != 0 {
		if len(currentLegacy.Networks) != 0 {
			config.Networks.mapToApiUpdate(currentLegacy.Networks, bPtr, deletePtr)
		} else {
			config.Networks.mapToApiCreate(bPtr)
		}
	}
	if len(config.PciDevices) != 0 {
		if len(currentLegacy.PciDevices) != 0 {
			config.PciDevices.mapToApiUpdate(currentLegacy.PciDevices, bPtr, deletePtr)
		} else {
			config.PciDevices.mapToApiCreate(bPtr)
		}
	}
	if config.Tags != nil {
		if cur := current.raw.GetTags(); len(cur) != 0 {
			if v, ok := config.Tags.mapToApiUpdate(cur); ok {
				builder.WriteString("&" + guestApiKeyTags + "=")
				builder.WriteString(v)
			}
		} else {
			if v := config.Tags.mapToApiCreate(); v != "" {
				builder.WriteString("&" + guestApiKeyTags + "=")
				builder.WriteString(v)
			}
		}
	}
	if config.USBs != nil {
		if currentLegacy.USBs != nil {
			config.USBs.mapToApiUpdate(currentLegacy.USBs, bPtr, deletePtr)
		} else if len(config.USBs) > 0 {
			config.USBs.mapToApiCreate(bPtr)
		}
	}
	if config.Watchdog != nil {
		if currentLegacy.Watchdog != nil {
			config.Watchdog.mapToApiUpdate(currentLegacy.Watchdog, bPtr, deletePtr)
		} else if !config.Watchdog.Delete {
			config.Watchdog.mapToApiCreate(bPtr)
		}
	}

	if delete.Len() > 0 {
		if v, ok := params["delete"]; ok {
			params["delete"] = v.(string) + delete.String()
		} else {
			builder.WriteString("&delete=")
			builder.WriteString(delete.String()[1:]) // remove leading '&'
		}
	}
	if len(params) == 0 {
		params = nil
	}
	if builder.Len() > 0 {
		return params, new(bytes.NewBufferString(builder.String()[1:]).Bytes())
	}
	return params, nil
}

func (config *ConfigQemu) mapToStruct(vmr *VmRef, params map[string]interface{}) error {
	// vmConfig Sample: map[ cpu:host
	// net0:virtio=62:DF:XX:XX:XX:XX,bridge=vmbr0
	// ide2:local:iso/xxx-xx.iso,media=cdrom memory:2048
	// smbios1:uuid=8b3bf833-aad8-4545-xxx-xxxxxxx digest:aa6ce5xxxxx1b9ce33e4aaeff564d4 sockets:1
	// name:terraform-ubuntu1404-template bootdisk:virtio0
	// virtio0:ProxmoxxxxISCSI:vm-1014-disk-2,size=4G
	// description:Base image
	// cores:2 ostype:l26

	if vmr != nil {
		if vmr.node != "" {
			nodeCopy := vmr.node
			config.Node = &nodeCopy
		}
		if vmr.pool != "" {
			poolCopy := PoolName(vmr.pool)
			config.Pool = &poolCopy
		}
		if vmr.vmId != 0 {
			idCopy := vmr.vmId
			config.ID = &idCopy
		}
	}

	if _, isSet := params["args"]; isSet {
		config.Args = strings.TrimSpace(params["args"].(string))
	}
	if _, isSet := params["bootdisk"]; isSet {
		config.BootDisk = params["bootdisk"].(string)
	}
	if _, isSet := params["bios"]; isSet {
		config.Bios = params["bios"].(string)
	}
	if _, isSet := params["hookscript"]; isSet {
		config.Hookscript = params["hookscript"].(string)
	}
	if _, isSet := params["machine"]; isSet {
		config.Machine = params["machine"].(string)
	}
	if _, isSet := params["kvm"]; isSet {
		config.QemuKVM = util.Pointer(Itob(int(params["kvm"].(float64))))
	}
	if _, isSet := params["ostype"]; isSet {
		config.QemuOs = params["ostype"].(string)
	}
	if _, isSet := params["scsihw"]; isSet {
		config.Scsihw = params["scsihw"].(string)
	}
	if _, isSet := params["smbios1"]; isSet {
		config.Smbios1 = params["smbios1"].(string)
	}

	if config.Disks != nil && config.Disks.Ide != nil && config.Disks.Ide.Disk_2 != nil && config.Disks.Ide.Disk_2.CdRom != nil {
		config.Iso = config.Disks.Ide.Disk_2.CdRom.Iso
	}

	// Add unused disks
	// unused0:local:100/vm-100-disk-1.qcow2
	unusedDiskNames := []string{}
	for k := range params {
		// look for entries from the config in the format "unusedX:<storagepath>" where X is an integer
		if unusedDiskName := rxUnusedDiskName.FindStringSubmatch(k); len(unusedDiskName) > 0 {
			unusedDiskNames = append(unusedDiskNames, unusedDiskName[0])
		}
	}
	// if len(unusedDiskNames) > 0 {
	// 	log.Printf("[DEBUG] unusedDiskNames: %v", unusedDiskNames)
	// }

	if len(unusedDiskNames) > 0 {
		config.QemuUnusedDisks = QemuDevices{}
		for _, unusedDiskName := range unusedDiskNames {
			unusedDiskConfStr := params[unusedDiskName].(string)
			finalDiskConfMap := QemuDevice{}

			// parse "unused0" to get the id '0' as an int
			id := rxDeviceID.FindStringSubmatch(unusedDiskName)
			diskID, err := strconv.Atoi(id[0])
			if err != nil {
				return fmt.Errorf("unable to parse unused disk id from input string '%v' tried to convert '%v' to integer", unusedDiskName, diskID)
			}
			finalDiskConfMap["slot"] = diskID

			// parse the attributes from the unused disk
			// extract the storage and file path from the unused disk entry
			parsedUnusedDiskMap := ParsePMConf(unusedDiskConfStr, "storage+file")
			storageName, fileName := ParseSubConf(parsedUnusedDiskMap["storage+file"].(string), ":")
			finalDiskConfMap["storage"] = storageName
			finalDiskConfMap["file"] = fileName

			config.QemuUnusedDisks[diskID] = finalDiskConfMap
			config.QemuUnusedDisks[diskID] = finalDiskConfMap
			config.QemuUnusedDisks[diskID] = finalDiskConfMap
		}
	}
	//Display

	if vga, isSet := params["vga"]; isSet {
		vgaList := strings.Split(vga.(string), ",")
		vgaMap := QemuDevice{}

		vgaMap.readDeviceConfig(vgaList)
		if len(vgaMap) > 0 {
			config.QemuVga = vgaMap
		}
	}

	return nil
}

// Deprecated: use QemuGuestInterface.Update() instead.
func (config ConfigQemu) Update(ctx context.Context, rebootIfNeeded bool, vmr *VmRef, client *Client) (rebootRequired bool, err error) {
	if vmr == nil {
		vmr = &VmRef{}
	}
	err = client.New().QemuGuest.Update(ctx, *vmr, rebootIfNeeded, false, config)
	return
}

func (config ConfigQemu) updateNoCheck(
	ctx context.Context, c *clientAPI, version Version, client *Client,
	allowRestart bool, vmr *VmRef,
	currentLegacy *ConfigQemu, updateConfig configQemuUpdate,
) (rebootRequired bool, err error) {
	// TODO add digest during update to check if the config has changed

	ref := QemuRef{ID: vmr.vmId, Node: vmr.node}.generalize()

	var urlBuilder strings.Builder
	urlBuilder.WriteString("/qemu/")
	urlBuilder.WriteString(ref.ID.String())
	urlBuilder.WriteString("/config")
	urlPart := urlBuilder.String()
	deleteBuilder := &strings.Builder{} // this is for items that should be removed before they can be created again e.g. cloud-init disks. (convert to array when needed)

	var currentState *PowerState
	var desiredState *PowerState
	if config.State != nil {
		desiredState = config.State
		var raw *rawGuestStatus
		raw, err = ref.status(ctx, c)
		if err != nil {
			return false, err
		}
		tmpState := raw.GetState()
		if *desiredState == PowerStateStopped && *desiredState != tmpState {
			if err = ref.shutdown(ctx, c); err != nil {
				return false, err
			}
		}
		currentState = &tmpState
	}

	var markedDisks qemuUpdateChanges
	if config.Disks != nil {
		updateConfig.disks, _ = updateConfig.raw.GetDisks()
		if updateConfig.disks != nil {
			markedDisks = *config.Disks.markDiskChanges(*updateConfig.disks)
			for i := range markedDisks.Move { // move disk to different storage or change disk format
				if err = markedDisks.Move[i].move(ctx, true, vmr, c); err != nil {
					return
				}
			}
			if err = resizeDisks(ctx, ref, c, markedDisks.Resize); err != nil { // increase Disks in size
				return false, err
			}
			config.Disks.cloudInitRemove(*updateConfig.disks, deleteBuilder)
		}
	}

	if config.TPM != nil && currentLegacy.TPM != nil { // delete or move TPM
		if disk := config.TPM.markChanges(*currentLegacy.TPM, deleteBuilder); disk != nil { // move
			if err = disk.move(ctx, true, vmr, c); err != nil {
				return false, err
			}
		}
	}

	if config.EfiDisk != nil {
		updateConfig.efiDisk = updateConfig.raw.GetEfiDisk()
		if updateConfig.efiDisk != nil {
			if disk := config.EfiDisk.markChangesUnsafe(updateConfig.efiDisk); disk != nil {
				if currentState == nil || *currentState != PowerStateStopped {
					desiredState, err = shutdownIfRunning(ctx, c, ref, desiredState, allowRestart)
					if err != nil {
						return false, err
					}
					currentState = new(PowerStateStopped)
				}
				if err = disk.move(ctx, true, vmr, c); err != nil {
					return false, err
				}
			}
		}
	}

	var pending bool

	if deleteBuilder.Len() > 0 {
		pending = true
		itemsToDeleteBeforeUpdate := deleteBuilder.String()[len(comma):] // remove leading comma
		cl := client.new().apiRaw()
		urlBuilder = strings.Builder{}
		urlBuilder.WriteString("/nodes/")
		urlBuilder.WriteString(ref.Node.String())
		urlBuilder.WriteString(urlPart)
		if err := cl.putRawRetry(ctx, urlBuilder.String(), new([]byte("delete="+itemsToDeleteBeforeUpdate)), 3); err != nil {
			return false, fmt.Errorf("error updating VM: %v", err)
		}
	}

	// Deleting items can create pending changes.
	// Moving disks changes the disk id. we need to get the config again if any disk was moved.
	if pending || len(markedDisks.Move) != 0 {
		var rawConfig map[string]any
		rawConfig, rebootRequired, err = ref.pendingConfig(ctx, c)
		if err != nil {
			return
		}
		raw := &rawConfigQemu{a: rawConfig, id: vmr.vmId, node: vmr.node}
		currentLegacy, err = raw.get(*vmr)
		if err != nil {
			return
		}
		// Moving a disk can change its volume path (e.g. "100/vm-100-disk-0.qcow2" on directory storage becomes "vm-100-disk-0" on LVM).
		// mapToApiUpdate() builds the disk values from updateConfig, so it has to be based on the refreshed config as well.
		updateConfig.raw = raw
		if updateConfig.disks != nil {
			updateConfig.disks, _ = raw.GetDisks()
		}
		if updateConfig.efiDisk != nil {
			updateConfig.efiDisk = raw.GetEfiDisk()
		}
		if rebootRequired { // shutdown vm if reboot is required
			desiredState, err = shutdownIfRunning(ctx, c, ref, desiredState, allowRestart)
			if err != nil {
				return false, err
			}
			rebootRequired = false
		}
	}

	if config.Node != nil && currentLegacy.Node != nil && *config.Node != *currentLegacy.Node { // Migrate VM
		if err = ref.migrate(ctx, c, *config.Node, true); err != nil {
			return
		}

		// Set node to the node the VM was migrated to
		ref.Node = *config.Node
		vmr.node = ref.Node

		// After migration, we must wait for the lock to be released.
		if err = waitForMigrationLockRelease(ctx, client, ref); err != nil {
			return
		}
	}

	params, body := config.mapToApiUpdate(currentLegacy, updateConfig, version)
	body = combineParamsAndBody(params, body)
	if body != nil {
		urlBuilder = strings.Builder{}
		urlBuilder.WriteString("/nodes/")
		urlBuilder.WriteString(ref.Node.String())
		urlBuilder.WriteString(urlPart)
		if err = c.putRawRetry(ctx, urlBuilder.String(), body, 3); err != nil {
			return false, fmt.Errorf("error updating VM: %v", err)
		}
		pending = true
	}

	if (currentState == nil || *currentState != PowerStateStopped) && pending { // Only check if we arent sure the guest is turned off, or it's not off.
		rebootRequired, err = ref.pendingChanges(ctx, c)
		if err != nil {
			return
		}
	}

	if err = resizeNewDisks(ctx, ref, c, config.Disks, currentLegacy.Disks); err != nil {
		return
	}

	if rebootRequired {
		if !allowRestart {
			return true, errors.New(ConfigQemu_Error_UnableToUpdateWithoutReboot)
		}
		if err = ref.reboot(ctx, c); err != nil {
			return true, err
		}
	}

	if config.Pool != nil { // update pool membership
		if err = ref.ID.setPool(ctx, client.new().apiRaw(), *config.Pool, currentLegacy.Pool, version); err != nil {
			return
		}
	}

	_, err = client.UpdateVMHA(ctx, new(ref.legacy()), config.HaState, config.HaGroup)

	if desiredState != nil && *desiredState == PowerStateRunning {
		if currentState == nil {
			var raw *rawGuestStatus
			raw, err = ref.status(ctx, c)
			if err != nil {
				return false, nil
			}
			currentState = util.Pointer(raw.GetState())
		}
		if *desiredState != *currentState {
			if err = ref.start(ctx, c); err != nil {
				return false, err
			}
		}
	}

	return
}

// returns the desired state as the current when no state was provided, so we can revert back to it later.
func shutdownIfRunning(ctx context.Context, c *clientAPI, ref guestRef, desired *PowerState, allowRestart bool) (*PowerState, error) {
	raw, err := ref.status(ctx, c)
	if err != nil {
		return nil, err
	}
	current := raw.GetState()
	if current != PowerStateStopped {
		if !allowRestart {
			return nil, errors.New(ConfigQemu_Error_UnableToUpdateWithoutReboot)
		}
		if desired == nil {
			desired = &current
		}
		if err = ref.shutdown(ctx, c); err != nil {
			return nil, err
		}
	}
	return desired, nil
}

func (config ConfigQemu) Validate(current *ConfigQemu, version Version) (err error) {
	// TODO test all other use cases
	// TODO has no context about changes caused by updating the vm
	if current == nil { // Create
		if config.ID != nil {
			if err = config.ID.Validate(); err != nil {
				return
			}
		}
		if config.Node == nil {
			return errors.New(ConfigQemu_Error_NodeRequired)
		}
		if err = config.Node.Validate(); err != nil {
			return
		}
		if config.Architecture != nil {
			if err = config.Architecture.Validate(); err != nil {
				return
			}
		}
		if config.Memory == nil {
			return errors.New(ConfigQemu_Error_MemoryRequired)
		} else {
			if err = config.Memory.Validate(nil); err != nil {
				return
			}
		}
		if config.Networks != nil {
			if err = config.Networks.Validate(nil); err != nil {
				return
			}
		}
		if config.RandomnessDevice != nil {
			if err = config.RandomnessDevice.validateCreate(); err != nil {
				return
			}
		}
		if config.TPM != nil {
			if err = config.TPM.Validate(nil); err != nil {
				return
			}
		}
		if err = config.validateCreate(version); err != nil {
			return
		}
	} else { // Update
		if config.Node != nil {
			if err = config.Node.Validate(); err != nil {
				return
			}
		}
		if config.Memory != nil {
			if err = config.Memory.Validate(current.Memory); err != nil {
				return
			}
		}
		if config.Networks != nil {
			if err = config.Networks.Validate(current.Networks); err != nil {
				return
			}
		}
		if config.RandomnessDevice != nil {
			if err = config.RandomnessDevice.Validate(current.RandomnessDevice); err != nil {
				return
			}
		}
		if config.TPM != nil {
			if err = config.TPM.Validate(current.TPM); err != nil {
				return
			}
		}
		if err = config.validateUpdate(current, version); err != nil {
			return
		}
	}
	// Shared
	if config.Agent != nil {
		if err = config.Agent.Validate(); err != nil {
			return
		}
	}
	if config.CloudInit != nil {
		if err = config.CloudInit.Validate(version); err != nil {
			return
		}
	}
	if config.Disks != nil {
		err = config.Disks.Validate()
		if err != nil {
			return
		}
	}
	if config.Name != nil {
		if err = config.Name.Validate(); err != nil {
			return
		}
	}
	if config.Pool != nil && *config.Pool != "" {
		if err = config.Pool.Validate(version); err != nil {
			return
		}
	}
	if len(config.Serials) > 0 {
		if err = config.Serials.Validate(); err != nil {
			return
		}
	}
	if config.Tags != nil {
		if err := (*config.Tags).Validate(); err != nil {
			return err
		}
	}
	return
}

// shared
func (config ConfigQemu) validate() error {
	if config.Boot != nil {
		if err := config.Boot.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (config ConfigQemu) validateCreate(version Version) error {
	if config.CPU == nil {
		return errors.New(ConfigQemu_Error_CpuRequired)
	} else {
		if err := config.CPU.validateCreate(version); err != nil {
			return err
		}
	}
	if config.EfiDisk != nil {
		if err := config.EfiDisk.validateCreate(); err != nil {
			return err
		}
	}
	if config.PciDevices != nil {
		if err := config.PciDevices.validateCreate(); err != nil {
			return err
		}
	}
	if config.USBs != nil {
		if err := config.USBs.validateCreate(); err != nil {
			return err
		}
	}
	if config.Watchdog != nil {
		if err := config.Watchdog.validateCreate(); err != nil {
			return err
		}
	}
	return config.validate()
}

func (config ConfigQemu) validateUpdate(current *ConfigQemu, version Version) (err error) {
	if config.CPU != nil {
		if err = config.CPU.validateUpdate(current.CPU, version); err != nil {
			return
		}
	}
	if config.EfiDisk != nil {
		if current.EfiDisk != nil { // update
			err = config.EfiDisk.validateUpdate()
		} else { // create
			err = config.EfiDisk.validateCreate()
		}
		if err != nil {
			return
		}
	}
	if config.PciDevices != nil {
		if len(current.PciDevices) > 0 { // update
			err = config.PciDevices.validateUpdate(current.PciDevices)
		} else {
			err = config.PciDevices.validateCreate()
		}
		if err != nil {
			return
		}
	}
	if config.USBs != nil {
		if len(current.USBs) > 0 { // update
			err = config.USBs.validateUpdate(current.USBs)
		} else {
			err = config.USBs.validateCreate()
		}
		if err != nil {
			return
		}
	}
	if config.Watchdog != nil {
		if current.Watchdog != nil { // update
			err = config.Watchdog.validateUpdate()
		} else { // create
			err = config.Watchdog.validateCreate()
		}
		if err != nil {
			return
		}
	}
	return config.validate()
}

/*
CloneVm
Example: request

nodes/proxmox1-xx/qemu/1012/clone

newid:145
name:tf-clone1
target:proxmox1-xx
full:1
storage:xxx
*/
// Deprecated: use VmRef.CloneQemu() instead
func (config ConfigQemu) CloneVm(ctx context.Context, sourceVmr *VmRef, vmr *VmRef, client *Client) (err error) {
	vmr.SetVmType(GuestQemu)
	var storage string
	var format string
	fullClone := "1"
	if config.FullClone != nil {
		fullClone = strconv.Itoa(*config.FullClone)
	}
	if disk0Storage, ok := config.QemuDisks[0]["storage"].(string); ok && len(disk0Storage) > 0 {
		storage = disk0Storage
	}
	if disk0Format, ok := config.QemuDisks[0]["format"].(string); ok && len(disk0Format) > 0 {
		format = disk0Format
	}
	params := map[string]interface{}{
		"newid":  vmr.vmId,
		"target": vmr.node,
		"name":   config.Name,
		"full":   fullClone,
	}
	if vmr.pool != "" {
		params["pool"] = vmr.pool
	}

	if fullClone == "1" {
		if storage != "" {
			params["storage"] = storage
		}
		if format != "" {
			params["format"] = format
		}
	}

	_, err = client.CloneQemuVm(ctx, sourceVmr, params)
	return err
}

func NewConfigQemuFromJson(input []byte) (config *ConfigQemu, err error) {
	config = &ConfigQemu{}
	err = json.Unmarshal([]byte(input), config)
	if err != nil {
		log.Fatal(err)
	}
	return
}

var (
	rxDeviceID       = regexp.MustCompile(`\d+`)
	rxUnusedDiskName = regexp.MustCompile(`^(unused)\d+`)
	rxNicName        = regexp.MustCompile(`net\d+`)
	rxMpName         = regexp.MustCompile(`mp\d+`)
)

// Useful waiting for ISO install to complete
func WaitForShutdown(ctx context.Context, vmr *VmRef, client *Client) (err error) {
	for ii := 0; ii < 100; ii++ {
		raw, err := vmr.GetRawGuestStatus(ctx, client)
		if err != nil {
			log.Print("Wait error:")
			log.Println(err)
		} else if raw.GetState() == PowerStateStopped {
			return nil
		}
		time.Sleep(5 * time.Second)
	}
	return fmt.Errorf("not shutdown within wait time")
}

// This is because proxmox create/config API won't let us make usernet devices
func SshForwardUsernet(ctx context.Context, vmr *VmRef, client *Client) (sshPort string, err error) {
	raw, err := vmr.GetRawGuestStatus(ctx, client)
	if err != nil {
		return "", err
	}
	if raw.GetState() == PowerStateStopped {
		return "", fmt.Errorf("VM must be running first")
	}
	sshPort = strconv.Itoa(int(vmr.VmId()) + 22000)
	_, err = client.MonitorCmd(ctx, vmr, "netdev_add user,id=net1,hostfwd=tcp::"+sshPort+"-:22")
	if err != nil {
		return "", err
	}
	_, err = client.MonitorCmd(ctx, vmr, "device_add virtio-net-pci,id=net1,netdev=net1,addr=0x13")
	if err != nil {
		return "", err
	}
	return
}

// device_del net1
// netdev_del net1
func RemoveSshForwardUsernet(ctx context.Context, vmr *VmRef, client *Client) (err error) {
	raw, err := vmr.GetRawGuestStatus(ctx, client)
	if err != nil {
		return err
	}
	if raw.GetState() == PowerStateStopped {
		return fmt.Errorf("VM must be running first")
	}
	_, err = client.MonitorCmd(ctx, vmr, "device_del net1")
	if err != nil {
		return err
	}
	_, err = client.MonitorCmd(ctx, vmr, "netdev_del net1")
	if err != nil {
		return err
	}
	return nil
}

func MaxVmId(ctx context.Context, client *Client) (max int, err error) {
	vms, err := client.GetResourceList(ctx, resourceListGuest)
	max = 100
	for vmii := range vms {
		vm := vms[vmii].(map[string]interface{})
		vmid := int(vm["vmid"].(float64))
		if vmid > max {
			max = vmid
		}
	}
	return
}

func SendKeysString(ctx context.Context, vmr *VmRef, client *Client, keys string) (err error) {
	raw, err := vmr.GetRawGuestStatus(ctx, client)
	if err != nil {
		return err
	}
	if raw.GetState() == PowerStateStopped {
		return fmt.Errorf("VM must be running first")
	}
	for _, r := range keys {
		c := string(r)
		lower := strings.ToLower(c)
		if c != lower {
			c = "shift-" + lower
		} else {
			switch c {
			case "!":
				c = "shift-1"
			case "@":
				c = "shift-2"
			case "#":
				c = "shift-3"
			case "$":
				c = "shift-4"
			case "%%":
				c = "shift-5"
			case "^":
				c = "shift-6"
			case "&":
				c = "shift-7"
			case "*":
				c = "shift-8"
			case "(":
				c = "shift-9"
			case ")":
				c = "shift-0"
			case "_":
				c = "shift-minus"
			case "+":
				c = "shift-equal"
			case " ":
				c = "spc"
			case "/":
				c = "slash"
			case "\\":
				c = "backslash"
			case ",":
				c = "comma"
			case "-":
				c = "minus"
			case "=":
				c = "equal"
			case ".":
				c = "dot"
			case "?":
				c = "shift-slash"
			}
		}
		_, err = client.MonitorCmd(ctx, vmr, "sendkey "+c)
		if err != nil {
			return err
		}
		time.Sleep(1 * time.Millisecond)
	}
	return nil
}

// Given a QemuDevice, return a param string to give to ProxMox
func formatDeviceParam(device QemuDevice) string {
	deviceConfParams := QemuDeviceParam{}
	deviceConfParams = deviceConfParams.createDeviceParam(device, nil)
	return strings.Join(deviceConfParams, ",")
}

// Given a QemuDevice (representing a disk), return a param string to give to ProxMox
func FormatDiskParam(disk QemuDevice) string {
	diskConfParam := QemuDeviceParam{}

	if volume, ok := disk["volume"]; ok && volume != "" {
		diskConfParam = append(diskConfParam, volume.(string))

		if size, ok := disk["size"]; ok && size != "" {
			diskConfParam = append(diskConfParam, fmt.Sprintf("size=%v", disk["size"]))
		}
	} else {
		volumeInit := fmt.Sprintf("%v:%v", disk["storage"], DiskSizeGB(disk["size"]))
		diskConfParam = append(diskConfParam, volumeInit)
	}

	// Set cache if not none (default).
	if cache, ok := disk["cache"]; ok && cache != "none" {
		diskCache := fmt.Sprintf("cache=%v", disk["cache"])
		diskConfParam = append(diskConfParam, diskCache)
	}

	// Mountoptions
	if mountoptions, ok := disk["mountoptions"]; ok {
		options := []string{}
		for opt, enabled := range mountoptions.(map[string]interface{}) {
			if enabled.(bool) {
				options = append(options, opt)
			}
		}
		diskMountOpts := fmt.Sprintf("mountoptions=%v", strings.Join(options, ";"))
		diskConfParam = append(diskConfParam, diskMountOpts)
	}

	// Backup
	if backup, ok := disk["backup"].(bool); ok {
		// Backups are enabled by default (backup=1)
		// Only set the parameter if backups are explicitly disabled
		if !backup {
			diskConfParam = append(diskConfParam, "backup=0")
		}
	}

	// Keys that are not used as real/direct conf.
	ignoredKeys := []string{"backup", "key", "slot", "type", "storage", "file", "size", "cache", "volume", "container", "vm", "mountoptions", "storage_type"}

	// Rest of config.
	diskConfParam = diskConfParam.createDeviceParam(disk, ignoredKeys)

	return strings.Join(diskConfParam, ",")
}

func (p QemuDeviceParam) createDeviceParam(
	deviceConfMap QemuDevice,
	ignoredKeys []string,
) QemuDeviceParam {

	for key, value := range deviceConfMap {
		if ignored := slices.Contains(ignoredKeys, key); !ignored {
			var confValue interface{}
			if bValue, ok := value.(bool); ok && bValue {
				confValue = "1"
			} else if sValue, ok := value.(string); ok && len(sValue) > 0 {
				confValue = sValue
			} else if iValue, ok := value.(int); ok && iValue > 0 {
				confValue = iValue
			} else if iValue, ok := value.(float64); ok && iValue > 0 {
				confValue = iValue
			}
			if confValue != nil {
				deviceConf := fmt.Sprintf("%v=%v", key, confValue)
				p = append(p, deviceConf)
			}
		}
	}

	return p
}

// readDeviceConfig - get standard sub-conf strings where `key=value` and update conf map.
func (confMap QemuDevice) readDeviceConfig(confList []string) {
	// Add device config.
	for _, conf := range confList {
		key, value := ParseSubConf(conf, "=")
		confMap[key] = value
	}
}

func (c ConfigQemu) String() string { // String is for fmt.Stringer.
	jsConf, _ := json.Marshal(c)
	return string(jsConf)
}

// We have some special properties as they would have to be decoded more than once.
type configQemuUpdate struct {
	disks   *QemuStorages
	efiDisk *EfiDisk
	raw     *rawConfigQemu
}

type RawConfigQemu interface {
	Get(VmRef) (*ConfigQemu, error)
	GetAgent() *QemuGuestAgent
	GetArchitecture() *QemuCpuArchitecture
	GetBoot() BootOrder
	GetCPU() QemuCPU
	GetCloudInit() *CloudInit
	GetDescription() string
	GetDisks() (disks *QemuStorages, linkedID *GuestID)
	GetEfiDisk() *EfiDisk
	GetHotPlug() HotPlug
	GetID() GuestID
	GetMemory() *QemuMemory
	GetName() GuestName
	GetNetworks() QemuNetworkInterfaces
	GetNode() NodeName
	GetPciDevices() QemuPciDevices
	GetProtection() bool
	GetRandomnessDevice() *VirtIoRNG
	GetSerials() SerialInterfaces
	GetStartAtNodeBoot() bool
	GetStartupShutdown() *StartupAndShutdown
	GetTPM() *TpmState
	GetTablet() bool
	GetTags() Tags
	GetUSBs() QemuUSBs
	GetWatchdog() *Watchdog
}

var _ RawConfigQemu = (*rawConfigQemu)(nil)

type rawConfigQemu struct {
	_    noCopy.True
	a    map[string]any
	node NodeName
	id   GuestID
}

func (raw *rawConfigQemu) Get(vmr VmRef) (*ConfigQemu, error) {
	config, err := raw.get(vmr)
	if err != nil {
		return nil, err
	}
	config.defaults()
	return config, nil
}

func (raw *rawConfigQemu) get(vmr VmRef) (*ConfigQemu, error) {
	config := ConfigQemu{
		Agent:            raw.GetAgent(),
		Architecture:     raw.GetArchitecture(),
		Boot:             new(raw.GetBoot()),
		CPU:              new(raw.GetCPU()),
		CloudInit:        raw.GetCloudInit(),
		Description:      util.Pointer(raw.GetDescription()),
		EfiDisk:          raw.GetEfiDisk(),
		HaGroup:          vmr.HaGroup(),
		HaState:          vmr.HaState(),
		HotPlug:          new(raw.GetHotPlug()),
		ID:               new(raw.GetID()),
		Memory:           raw.GetMemory(),
		Name:             util.Pointer(raw.GetName()),
		Networks:         raw.GetNetworks(),
		Node:             new(raw.GetNode()),
		PciDevices:       raw.GetPciDevices(),
		Protection:       util.Pointer(raw.GetProtection()),
		RandomnessDevice: raw.GetRandomnessDevice(),
		Serials:          raw.GetSerials(),
		StartAtNodeBoot:  util.Pointer(raw.GetStartAtNodeBoot()),
		StartupShutdown:  raw.GetStartupShutdown(),
		TPM:              raw.GetTPM(),
		Tablet:           util.Pointer(raw.GetTablet()),
		Tags:             new(raw.GetTags()),
		USBs:             raw.GetUSBs(),
		Watchdog:         raw.GetWatchdog(),
	}
	config.Disks, config.LinkedID = raw.GetDisks()
	if err := config.mapToStruct(&vmr, raw.a); err != nil {
		return nil, err
	}
	return &config, nil
}

func (raw *rawConfigQemu) GetDescription() string {
	if v, isSet := raw.a[qemuApiKeyDescription]; isSet {
		return v.(string)
	}
	return ""
}

func (raw *rawConfigQemu) GetID() GuestID { return raw.id }

func (raw *rawConfigQemu) GetName() GuestName {
	if v, isSet := raw.a[qemuApiKeyName]; isSet {
		return GuestName(v.(string))
	}
	return ""
}

func (raw *rawConfigQemu) GetNode() NodeName { return raw.node }

func (raw *rawConfigQemu) GetProtection() bool {
	if v, isSet := raw.a[qemuApiKeyProtection]; isSet {
		return int(v.(float64)) == 1
	}
	return false
}

func (raw *rawConfigQemu) GetStartAtNodeBoot() bool { return startAtNodeBootMapToSDK(raw.a) }

func (raw *rawConfigQemu) GetStartupShutdown() *StartupAndShutdown {
	return StartupAndShutdown{}.mapToSDK(raw.a)
}

func (raw *rawConfigQemu) GetTablet() bool {
	if v, isSet := raw.a[qemuApiKeyTablet]; isSet {
		return int(v.(float64)) == 1
	}
	return true
}

func (raw *rawConfigQemu) GetTags() Tags {
	var t Tags
	if v, isSet := raw.a[guestApiKeyTags]; isSet {
		t.mapToSDK(v.(string))
	}
	return t
}

const (
	qemuApiKeyArchitecture      = "arch"
	qemuApiKeyBoot              = "boot"
	qemuApiKeyCloudInitCustom   = "cicustom"
	qemuApiKeyCloudInitPassword = "cipassword"
	qemuApiKeyCloudInitSshKeys  = "sshkeys"
	qemuApiKeyCloudInitUpgrade  = "ciupgrade"
	qemuApiKeyCloudInitUser     = "ciuser"
	qemuApiKeyCpuAffinity       = "affinity"
	qemuApiKeyCpuCores          = "cores"
	qemuApiKeyCpuLimit          = "cpulimit"
	qemuApiKeyCpuNuma           = "numa"
	qemuApiKeyCpuSockets        = "sockets"
	qemuApiKeyCpuType           = "cpu"
	qemuApiKeyCpuUnits          = "cpuunits"
	qemuApiKeyCpuVirtual        = "vcpus"
	qemuApiKeyDescription       = "description"
	qemuApiKeyEfiDisk           = "efidisk0"
	qemuApiKeyGuestAgent        = "agent"
	qemuApiKeyHotPlug           = "hotplug"
	qemuApiKeyMemoryBallooning  = "balloon"
	qemuApiKeyMemoryCapacity    = "memory"
	qemuApiKeyMemoryShares      = "shares"
	qemuApiKeyName              = "name"
	qemuApiKeyProtection        = "protection"
	qemuApiKeyRandomnessDevice  = "rng0"
	qemuApiKeyTPM               = "tpmstate0"
	qemuApiKeyTablet            = "tablet"
	qemuApiKeyWatchdog          = "watchdog"
	qemuPrefixApiKeyDiskIde     = "ide"
	qemuPrefixApiKeyDiskSCSI    = "scsi"
	qemuPrefixApiKeyDiskSata    = "sata"
	qemuPrefixApiKeyDiskVirtIO  = "virtio"
	qemuPrefixApiKeyNetwork     = "net"
	qemuPrefixApiKeyPCI         = "hostpci"
	qemuPrefixApiKeySerial      = "serial"
	qemuPrefixApiKeyUSB         = "usb"
)

// Deprecated: use QemuGuestInterface.Read() instead.
// NewRawConfigQemuFromApi returns the configuration of the Qemu guest.
// Including pending changes.
func NewRawConfigQemuFromApi(ctx context.Context, vmr *VmRef, client *Client) (RawConfigQemu, error) {
	if client == nil {
		return nil, errors.New(Client_Error_Nil)
	}
	if err := client.CheckVmRef(ctx, vmr); err != nil {
		return nil, err
	}
	return client.New().QemuGuest.Read(ctx, vmr)
}

func guestGetRawQemuConfig_Unsafe(ctx context.Context, ref guestRef, c *clientAPI) (*rawConfigQemu, error) {
	rawConfig, err := c.getGuestConfig(ctx, ref)
	if err != nil {
		return nil, err
	}
	return &rawConfigQemu{a: rawConfig, id: ref.ID, node: ref.Node}, nil
}

// Deprecated: use QemuGuestInterface.ReadActive() instead.
// NewActiveRawConfigQemuFromApi returns the active configuration of the Qemu guest.
// Without pending changes.
func NewActiveRawConfigQemuFromApi(ctx context.Context, vmr *VmRef, c *Client) (raw RawConfigQemu, pending bool, err error) {
	return c.New().QemuGuest.ReadActive(ctx, vmr)
}

func guestGetActiveRawQemuConfig_Unsafe(ctx context.Context, vmr *VmRef, c *clientAPI) (raw *rawConfigQemu, pending bool, err error) {
	var tmpConfig map[string]any
	tmpConfig, pending, err = vmr.toGuestRef().pendingConfig(ctx, c)
	if err != nil {
		return nil, false, err
	}
	return &rawConfigQemu{a: tmpConfig, id: vmr.vmId, node: vmr.node}, pending, nil
}

// Deprecated: use QemuGuestInterface.Read() instead.
func NewConfigQemuFromApi(ctx context.Context, vmr *VmRef, client *Client) (*ConfigQemu, error) {
	raw, err := guestGetQemuConfig(ctx, vmr, client, client.api())
	if err != nil {
		return nil, err
	}
	return raw.Get(*vmr)
}

func guestGetQemuConfig(ctx context.Context, vmr *VmRef, client *Client, c *clientAPI) (raw *rawConfigQemu, err error) {
	var vmInfo map[string]interface{}
	for ii := 0; ii < 3; ii++ {
		raw, err = guestGetRawQemuConfig_Unsafe(ctx, vmr.toGuestRef(), c)
		if err != nil {
			return nil, err
		}
		// TODO: this is a workaround for the issue that GetVmConfig will not always return the guest info
		vmInfo, err = client.GetVmInfo(ctx, vmr)
		if err != nil {
			return nil, err
		}
		// this can happen:
		// {"data":{"lock":"clone","digest":"eb54fb9d9f120ba0c3bdf694f73b10002c375c38","description":" qmclone temporary file\n"}})
		if vmInfo["lock"] == nil {
			break
		} else {
			time.Sleep(8 * time.Second)
		}
	}

	if vmInfo["lock"] != nil {
		return nil, fmt.Errorf("vm locked, could not obtain config")
	}
	if v, isSet := vmInfo["pool"]; isSet { // TODO: this is a workaround for the issue that GetVmConfig will not always return the guest info
		vmr.pool = PoolName(v.(string))
	}

	// HAstate is return by the api for a vm resource type but not the HAgroup
	err = client.ReadVMHA(ctx, vmr) // TODO: can be optimized, uses same API call as GetVmConfig and GetVmInfo
	if apiErr, ok := err.(*ApiError); ok {
		if strings.HasPrefix(apiErr.Message, "no such resource") {
			err = nil
		}
	}
	return
}

func waitForMigrationLockRelease(ctx context.Context, client *Client, ref guestRef) error {
	// Give a little time for the lock to potentially appear before we start polling.
	time.Sleep(5 * time.Second)

	timeout := time.After(10 * time.Minute) // 10 minutes, as large migrations can take a while.
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	targetNode := ref.Node

	for {
		select {
		case <-timeout:
			return fmt.Errorf("timed out waiting for VM %d to unlock on node %s after migration", ref.ID, targetNode)
		case <-ticker.C:
			// We need to create a new VmRef for GetVmInfo as it updates the node info in the ref.
			currentStatusVmr := NewVmRef(ref.ID)
			vmInfo, err := client.GetVmInfo(ctx, currentStatusVmr)
			if err != nil {
				log.Printf("[DEBUG] Waiting for VM %d to be available after migration, current error: %v", ref.ID, err)
				continue
			}

			// Check if the VM is on the target node yet.
			if currentStatusVmr.Node() != targetNode {
				log.Printf("[DEBUG] Waiting for VM %d to appear on node %s, currently on %s", ref.ID, targetNode, currentStatusVmr.Node())
				continue
			}

			// Once on the target node, check for a lock.
			if lock, ok := vmInfo["lock"]; !ok {
				log.Printf("[DEBUG] VM %d is on node %s and has no lock.", ref.ID, targetNode)
				return nil // Success!
			} else {
				log.Printf("[DEBUG] Waiting for VM %d on node %s to unlock. Current lock: %v", ref.ID, targetNode, lock)
			}
		}
	}
}

func readQemuConfig(ctx context.Context, ref guestRef, c *clientAPI) (*rawConfigQemu, error) {
	rawConfig, err := c.getGuestConfig(ctx, ref)
	if err != nil {
		return nil, err
	}
	return &rawConfigQemu{
		a:    rawConfig,
		id:   ref.ID,
		node: ref.Node,
	}, nil
}
