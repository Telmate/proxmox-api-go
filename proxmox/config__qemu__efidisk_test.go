package proxmox

import (
	"errors"
	"testing"

	"github.com/Telmate/proxmox-api-go/internal/util"
	"github.com/stretchr/testify/require"
)

func testData_ConfigQemu_EfiDisk_Api() qemuTestsApiFunc {
	return qemuTestsApiFunc(func() qemuTestsAPI {
		return qemuTestsAPI{
			createUpdate: []qemuTestCaseAPI{
				{name: `Import with explicit false`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Storage:         new(StorageName("local-lvm")),
						ImportFrom:      "local:import/vars.raw",
						PreEnrolledKeys: new(false),
						Type:            new(EfiDiskType4M)}},
					body: map[string]string{"efidisk0": "local-lvm%3A0%2Cimport-from%3Dlocal%3Aimport%2Fvars.raw%2Cpre-enrolled-keys%3D0%2Cefitype%3D4m"}},
				{name: `Import with explicit true`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Storage:         new(StorageName("local-lvm")),
						ImportFrom:      "/tmp/vars&test.fd",
						PreEnrolledKeys: new(true),
						Type:            new(EfiDiskType4M)}},
					body: map[string]string{"efidisk0": "local-lvm%3A0%2Cimport-from%3D%2Ftmp%2Fvars%26test.fd%2Cpre-enrolled-keys%3D1%2Cefitype%3D4m"}},
				{name: `PreEnrolledKeys True`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						PreEnrolledKeys: new(true)}},
					body: map[string]string{"efidisk0": "%3A1%2Cpre-enrolled-keys%3D1"}}, // :1,pre-enrolled-keys=1
				{name: `PreEnrolledKeys False`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						PreEnrolledKeys: new(false)}},
					body: map[string]string{"efidisk0": "%3A1"}}, // ":1"
				{name: `Type 2M`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskType2M)}},
					body: map[string]string{"efidisk0": "%3A1%2Cefitype%3D2m"}}, // ":1,efitype=2m"
				{name: `Type 4M`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskType4M)}},
					body: map[string]string{"efidisk0": "%3A1%2Cefitype%3D4m"}}, // ":1,efitype=4m"
				{name: `full`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Format:          new(QemuDiskFormat_Raw),
						PreEnrolledKeys: new(true),
						Storage:         new(StorageName("local-zfs")),
						Type:            new(EfiDiskType4M)}},
					body: map[string]string{"efidisk0": "local-zfs%3A1%2Cformat%3Draw%2Cpre-enrolled-keys%3D1%2Cefitype%3D4m"}}, // "local-zfs:1,format=raw,pre-enrolled-keys=1,efitype=4m"
				{name: `minimal`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1"}}, // "local-zfs:1"
				{name: `delete full, no effect`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Delete:          true,
						Format:          new(QemuDiskFormat_Raw),
						PreEnrolledKeys: new(true),
						Storage:         new(StorageName("local-zfs")),
						Type:            new(EfiDiskType4M)}}},
				{name: `delete minimal, no effect`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{Delete: true}}},
				{name: `unset`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type:    new(EfiDiskTypeUnset),
						Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1"}}, // "local-zfs:1"
			},
			update: []qemuTestCaseAPI{
				{name: `delete existing`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{Delete: true}},
					currentUpdate: configQemuUpdate{efiDisk: &EfiDisk{
						Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"delete": "efidisk0"}},
				{name: `change all`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Format:          new(QemuDiskFormat_Qcow2),
						PreEnrolledKeys: new(true),
						Storage:         new(StorageName("local-lvm")),
						Type:            new(EfiDiskType4M)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Format:          new(QemuDiskFormat_Raw),
							PreEnrolledKeys: new(false),
							Storage:         new(StorageName("local-zfs")),
							Type:            new(EfiDiskType2M)}},
					body: map[string]string{"efidisk0": "local-lvm%3A1%2Cformat%3Dqcow2%2Cpre-enrolled-keys%3D1%2Cefitype%3D4m"}}, // "local-lvm:1,format=qcow2,pre-enrolled-keys=1,efitype=4m"
				{name: `PreEnrolledKeys False`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						PreEnrolledKeys: new(false)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							PreEnrolledKeys: new(true),
							Storage:         new(StorageName("local-lvm"))}},
					body: map[string]string{"efidisk0": "local-lvm%3A1"}}, // "local-lvm:1"
				{name: `PreEnrolledKeys False same`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						PreEnrolledKeys: new(false)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							PreEnrolledKeys: new(false),
							Storage:         new(StorageName("local-zfs"))}}},
				{name: `PreEnrolledKeys True`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						PreEnrolledKeys: new(true)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							PreEnrolledKeys: new(false),
							Storage:         new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1%2Cpre-enrolled-keys%3D1"}}, // "local-zfs:1,pre-enrolled-keys=1"
				{name: `PreEnrolledKeys True same`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						PreEnrolledKeys: new(true)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							PreEnrolledKeys: new(true),
							Storage:         new(StorageName("local-zfs"))}}},
				{name: `Type 2M`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskType2M)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Type:    new(EfiDiskType4M),
							Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1%2Cefitype%3D2m"}}, // "local-zfs:1,efitype=2m"
				{name: `Type 2M same`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskType2M)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Type:    new(EfiDiskType2M),
							Storage: new(StorageName("local-zfs"))}}},
				{name: `Type 2M unset`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskTypeUnset)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Type:    new(EfiDiskType2M),
							Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1"}}, // "local-zfs:1"
				{name: `Type 4M`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskType4M)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Type:    new(EfiDiskType2M),
							Format:  new(QemuDiskFormat_Qcow2),
							Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1%2Cformat%3Dqcow2%2Cefitype%3D4m"}}, // "local-zfs:1,format=qcow2,efitype=4m"
				{name: `Type 4M same`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskType4M)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Type:    new(EfiDiskType4M),
							Storage: new(StorageName("local-zfs"))}}},
				{name: `Type 4M unset`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Type: new(EfiDiskTypeUnset)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Type:    new(EfiDiskType4M),
							Format:  new(QemuDiskFormat_Raw),
							Storage: new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-zfs%3A1%2Cformat%3Draw"}}, // "local-zfs:1,format=raw"
				{name: `Format no inherit`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Storage: new(StorageName("local-lvm")),
						Type:    new(EfiDiskTypeUnset)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Format:          new(QemuDiskFormat_Qcow2),
							Type:            new(EfiDiskType4M),
							PreEnrolledKeys: new(true),
							Storage:         new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-lvm%3A1%2Cpre-enrolled-keys%3D1"}}, // "local-lvm:1,pre-enrolled-keys=1"
				{name: `Format change`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Storage:         new(StorageName("local-lvm")),
						Format:          new(QemuDiskFormat_Raw),
						PreEnrolledKeys: new(false)}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Format:          new(QemuDiskFormat_Qcow2),
							Type:            new(EfiDiskType2M),
							PreEnrolledKeys: new(true),
							Storage:         new(StorageName("local-zfs"))}},
					body: map[string]string{"efidisk0": "local-lvm%3A1%2Cformat%3Draw%2Cefitype%3D2m"}}, // "local-lvm:1,format=raw,efitype=2m"
				{name: `Format, Storage change`,
					config: &ConfigQemu{EfiDisk: &EfiDisk{
						Format:  new(QemuDiskFormat_Vmdk),
						Storage: new(StorageName("local-zfs"))}},
					currentUpdate: configQemuUpdate{
						efiDisk: &EfiDisk{
							Format:  new(QemuDiskFormat_Qcow2),
							Storage: new(StorageName("local-lvm"))}}},
			},
		}
	})
}

func testData_ConfigQemu_EfiDisk_Validate() qemuTestTypeValidateFunc {
	return qemuTestTypeValidateFunc(func() (qemuTestTypeInvalid, qemuTestTypeValid) {
		invalid := qemuTestTypeInvalid{
			create: []qemuTestCaseInvalid{
				{name: `errors.New(EFiDisk_Error_StorageRequired)`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{}}),
					err:   errors.New(EFiDisk_Error_StorageRequired)},
			},
			createUpdate: []qemuTestCaseInvalid{
				{name: `QemuDiskFormat("").Error()`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Format:  new(QemuDiskFormat("invalid")),
						Storage: new(StorageName("local-zfs"))}}),
					err: QemuDiskFormat("").Error()},
				{name: `errors.New(EfiDiskType_Error)`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Format:  new(QemuDiskFormat_Raw),
						Storage: new(StorageName("local-zfs")),
						Type:    new(EfiDiskType("invalid"))}}),
					err: errors.New(EfiDiskType_Error)},
			},
		}
		valid := qemuTestTypeValid{
			createUpdate: []qemuTestCaseValid{
				{name: `full`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Format:          new(QemuDiskFormat("raw")),
						PreEnrolledKeys: new(true),
						Storage:         new(StorageName("local-zfs")),
						Type:            new(EfiDiskType("4m"))}}),
					current: &ConfigQemu{}},
				{name: `minimal`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Storage: new(StorageName("local-zfs"))}}),
					current: &ConfigQemu{}},
				{name: `delete full`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Delete:          true,
						Format:          new(QemuDiskFormat("raw")),
						PreEnrolledKeys: new(true),
						Storage:         new(StorageName("local-zfs")),
						Type:            new(EfiDiskType("4m"))}}),
					current: &ConfigQemu{}},
				{name: `delete minimal`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Delete: true}}),
					current: &ConfigQemu{}},
				{name: `unset`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Type:    new(EfiDiskType("")),
						Storage: new(StorageName("local-zfs"))}}),
					current: &ConfigQemu{}},
			},
			update: []qemuTestCaseValid{
				{name: `delete existing`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{Delete: true}}),
					current: &ConfigQemu{EfiDisk: &EfiDisk{
						Storage: new(StorageName("local-zfs"))}}},
				{name: `change all`,
					input: testQemuBaseConfig_Validate(ConfigQemu{EfiDisk: &EfiDisk{
						Format:          new(QemuDiskFormat("qcow2")),
						PreEnrolledKeys: new(true),
						Storage:         new(StorageName("local-lvm")),
						Type:            new(EfiDiskType("4m"))}}),
					current: &ConfigQemu{EfiDisk: &EfiDisk{
						Format:  new(QemuDiskFormat("raw")),
						Storage: new(StorageName("local-zfs")),
						Type:    new(EfiDiskType("2m"))}}},
			},
		}
		return invalid, valid
	})
}

func Test_ConfigQemu_EfiDisk_Api(t *testing.T) {
	t.Parallel()
	testData_ConfigQemu_EfiDisk_Api().Test(t)
}

func Test_ConfigQemu_EfiDisk_Validate(t *testing.T) {
	t.Parallel()
	testData_ConfigQemu_EfiDisk_Validate().Test(t)
}

func Test_EfiDisk_Validate(t *testing.T) {
	t.Parallel()
	validate := func(t *testing.T, config ConfigQemu, current *ConfigQemu, version Version, expectedErr error, valid bool) {
		t.Helper()
		var currentEfiDisk *EfiDisk
		if current != nil {
			currentEfiDisk = current.EfiDisk
		}
		err := config.EfiDisk.Validate(currentEfiDisk)
		if valid {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
			if expectedErr != nil {
				require.Equal(t, expectedErr, err)
			}
		}
	}
	testData_ConfigQemu_EfiDisk_Validate().Inject(t, validate)
}

func testData_EfiDiskGet() qemuTestGetFunc {
	return func() []qemuTestCaseGet {
		return []qemuTestCaseGet{
			{name: `all`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "test:104/vm-104-disk-0.qcow2,efitype=2m,size=4M,pre-enrolled-keys=1,ms-cert=2011"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Qcow2),
					MsCertType:      new(EfiMsCertType2011),
					PreEnrolledKeys: new(true),
					Size:            4096,
					Storage:         new(StorageName("test")),
					Type:            new(EfiDiskType2M)}})},
			{name: `minimal`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-lvm:vm-104-disk-0,size=1M"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					PreEnrolledKeys: new(false),
					Size:            1024,
					Storage:         new(StorageName("local-lvm"))}})},
			{name: `Type 2M`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-zfs:vm-1020-disk-0,size=1M,efitype=2m"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					PreEnrolledKeys: new(false),
					Size:            1024,
					Storage:         new(StorageName("local-zfs")),
					Type:            new(EfiDiskType2M)}})},
			{name: `Type 4M`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-zfs:vm-1020-disk-0,size=1M,efitype=4m"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					PreEnrolledKeys: new(false),
					Size:            1024,
					Storage:         new(StorageName("local-zfs")),
					Type:            new(EfiDiskType4M)}})},
			{name: `MsCertType 2011`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-zfs:vm-1020-disk-0,size=1M,ms-cert=2011"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					MsCertType:      new(EfiMsCertType2011),
					PreEnrolledKeys: new(false),
					Size:            1024,
					Storage:         new(StorageName("local-zfs"))}})},
			{name: `MsCertType 2023`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-zfs:vm-1020-disk-0,size=1M,ms-cert=2023"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					MsCertType:      new(EfiMsCertType2023),
					PreEnrolledKeys: new(false),
					Size:            1024,
					Storage:         new(StorageName("local-zfs"))}})},
			{name: `PreEnrolledKeys True`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-zfs:vm-1020-disk-0,size=1M,pre-enrolled-keys=1"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					PreEnrolledKeys: new(true),
					Size:            1024,
					Storage:         new(StorageName("local-zfs"))}})},
			{name: `PreEnrolledKeys False`,
				input: rawConfigQemu{a: map[string]any{"efidisk0": "local-zfs:vm-1020-disk-0,size=512K,pre-enrolled-keys=0"}},
				output: testQemuBaseConfig_get(ConfigQemu{EfiDisk: &EfiDisk{
					Format:          new(QemuDiskFormat_Raw),
					PreEnrolledKeys: new(false),
					Size:            512,
					Storage:         new(StorageName("local-zfs"))}})}}
	}
}

func Test_EfiDisk_markChanges(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   EfiDisk
		current *EfiDisk
		output  *qemuDiskMove
	}{
		{name: `explicit delete`,
			input:   EfiDisk{Delete: true},
			current: &EfiDisk{Storage: util.Pointer(StorageName("local-zfs"))}},
		{name: `change Storage`,
			input: EfiDisk{Storage: util.Pointer(StorageName("local-lvm"))},
			current: &EfiDisk{
				Format:  util.Pointer(QemuDiskFormat_Raw),
				Storage: util.Pointer(StorageName("local-zfs"))},
			output: &qemuDiskMove{Storage: "local-lvm", Id: QemuDiskId(qemuApiKeyEfiDisk)}},
		{name: `change Format only`,
			input: EfiDisk{Format: util.Pointer(QemuDiskFormat_Qcow2)},
			current: &EfiDisk{
				Format:  util.Pointer(QemuDiskFormat_Raw),
				Storage: util.Pointer(StorageName("local-lvm"))},
			output: &qemuDiskMove{
				Format:  util.Pointer(QemuDiskFormat_Qcow2),
				Storage: "local-lvm",
				Id:      QemuDiskId(qemuApiKeyEfiDisk)}},
		{name: `change Storage and Format`,
			input: EfiDisk{
				Format:  util.Pointer(QemuDiskFormat_Qcow2),
				Storage: util.Pointer(StorageName("local-zfs"))},
			current: &EfiDisk{
				Format:  util.Pointer(QemuDiskFormat_Raw),
				Storage: util.Pointer(StorageName("local-lvm"))},
			output: &qemuDiskMove{
				Format:  util.Pointer(QemuDiskFormat_Qcow2),
				Storage: "local-zfs",
				Id:      QemuDiskId(qemuApiKeyEfiDisk)}},
		{name: `change Storage and Format, replaced`,
			input: EfiDisk{
				Type:    util.Pointer(EfiDiskType4M),
				Format:  util.Pointer(QemuDiskFormat_Qcow2),
				Storage: util.Pointer(StorageName("local-zfs"))},
			current: &EfiDisk{
				Type:    util.Pointer(EfiDiskType2M),
				Format:  util.Pointer(QemuDiskFormat_Raw),
				Storage: util.Pointer(StorageName("local-lvm"))}},
		{name: `no change`,
			input: EfiDisk{
				Format:  util.Pointer(QemuDiskFormat_Raw),
				Storage: util.Pointer(StorageName("local-lvm"))},
			current: &EfiDisk{
				Format:  util.Pointer(QemuDiskFormat_Raw),
				Storage: util.Pointer(StorageName("local-lvm"))},
			output: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.output, test.input.markChangesUnsafe(test.current))
		})
	}
}

func Test_RawConfigQemu_GetEfiDisk(t *testing.T) {
	t.Parallel()
	testData_EfiDiskGet().Inject(t,
		func(t *testing.T, raw RawConfigQemu, output *ConfigQemu, _ error) {
			require.Equal(t, output.EfiDisk, raw.GetEfiDisk())
		})
}

func Test_RawConfigQemu_EfiDisk_Get(t *testing.T) {
	t.Parallel()
	testData_EfiDiskGet().Test(t)
}

func Test_EfiDisk_ImportFrom(t *testing.T) {
	t.Parallel()
	disk := EfiDisk{
		Storage:         new(StorageName("local-lvm")),
		ImportFrom:      "local:import/vars.raw",
		Type:            new(EfiDiskType4M),
		PreEnrolledKeys: new(false),
	}
	require.NoError(t, disk.Validate(nil))
	require.Error(t, disk.Validate(&EfiDisk{}))
	for _, change := range []func(*EfiDisk){
		func(d *EfiDisk) { d.Type = nil },
		func(d *EfiDisk) { d.Type = new(EfiDiskTypeUnset) },
		func(d *EfiDisk) { d.PreEnrolledKeys = nil },
		func(d *EfiDisk) { d.Delete = true },
		func(d *EfiDisk) { d.ImportFrom = "local:import/vars.raw,format=raw" },
		func(d *EfiDisk) { d.ImportFrom = " " },
		func(d *EfiDisk) { d.ImportFrom = "vars\n" },
	} {
		bad := disk
		change(&bad)
		require.Error(t, bad.Validate(nil))
	}
}
