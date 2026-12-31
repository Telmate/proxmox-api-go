package proxmox

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigContentValidate(t *testing.T) {
	type testCase struct {
		// Input values
		config ConfigContent
		// Output values
		err error
	}

	t.Run("TestConfigContentValidate",
		func(t *testing.T) {
			tests := []testCase{
				{
					ConfigContent{},
					errors.New("the value of (Node) may not be empty"),
				},
				{
					ConfigContent{
						Node: "test-node-01",
					},
					errors.New("the value of (Storage) may not be empty"),
				},
				{
					ConfigContent{
						Node:    "test-node-01",
						Storage: "test-storage-01",
					},
					errors.New("the value of (ContentType) may not be empty"),
				},
				{
					ConfigContent{
						Node:        "test-node-01",
						Storage:     "test-storage-01",
						ContentType: DownloadContentType_ISO,
					},
					errors.New("the value of (Filename) may not be empty"),
				},
				{
					ConfigContent{
						Node:        "test-node-01",
						Storage:     "test-storage-01",
						ContentType: DownloadContentType_ISO,
						Filename:    "test-filename-01",
					},
					errors.New("the value of (DownloadUrl) may not be empty"),
				},
				{
					ConfigContent{
						Node:        "test-node-01",
						Storage:     "test-storage-01",
						ContentType: DownloadContentType_ISO,
						Filename:    "test-filename-01",
						DownloadUrl: "test-url-01",
					},
					nil,
				},
				{
					ConfigContent{
						Node:        "test-node-01",
						Storage:     "test-storage-01",
						ContentType: DownloadContentType("INVALID"),
						Filename:    "test-filename-01",
						DownloadUrl: "test-url-01",
					},
					errors.New("Invalid value for DownloadContentType: INVALID. Use one of iso, vztempl, import"),
				},
				{
					ConfigContent{
						Node:        "test-node-01",
						Storage:     "test-storage-01",
						ContentType: DownloadContentType_ISO,
						Filename:    "test-filename-01",
						DownloadUrl: "test-url-01",
						Checksum:    "test-checksum-01",
					},
					errors.New("'Checksum' option requires 'ChecksumAlgorithm' to also be set"),
				},
				{
					ConfigContent{
						Node:              "test-node-01",
						Storage:           "test-storage-01",
						ContentType:       DownloadContentType_ISO,
						Filename:          "test-filename-01",
						DownloadUrl:       "test-url-01",
						Checksum:          "test-checksum-01",
						ChecksumAlgorithm: ChecksumAlgorithm_MD5,
					},
					nil,
				},
				{
					ConfigContent{
						Node:              "test-node-01",
						Storage:           "test-storage-01",
						ContentType:       DownloadContentType_ISO,
						Filename:          "test-filename-01",
						DownloadUrl:       "test-url-01",
						Checksum:          "test-checksum-01",
						ChecksumAlgorithm: ChecksumAlgorithm("INVALID"),
					},
					errors.New("Invalid value for ChecksumAlgorithm: INVALID. Use one of md5, sha1, sha224, sha256, sha384, sha512"),
				},
				{
					ConfigContent{
						Node:              "test-node-01",
						Storage:           "test-storage-01",
						ContentType:       DownloadContentType_ISO,
						Filename:          "test-filename-01",
						DownloadUrl:       "test-url-01",
						Checksum:          "test-checksum-01",
						ChecksumAlgorithm: ChecksumAlgorithm_MD5,
						Compression:       CompressionAlgorithm("INVALID"),
					},
					errors.New("Invalid value for CompressionAlgorithm: INVALID. Use one of lzo, gzip, zstd, bzip2"),
				},
				{
					ConfigContent{
						Node:              "test-node-01",
						Storage:           "test-storage-01",
						ContentType:       DownloadContentType_ISO,
						Filename:          "test-filename-01",
						DownloadUrl:       "test-url-01",
						Checksum:          "test-checksum-01",
						ChecksumAlgorithm: ChecksumAlgorithm_MD5,
						Compression:       CompressionAlgorithm_GZIP,
					},
					nil,
				},
			}

			for _, test := range tests {
				err := test.config.Validate()
				assert.Equal(t, test.err, err, "Unexpected outcome")
			}
		},
	)
}

func TestConfigContentMapToApiValues(t *testing.T) {
	type testCase struct {
		// Input values
		config ConfigContent
		// Output values
		expected map[string]any
	}

	t.Run("TestConfigContentValidate",
		func(t *testing.T) {
			tests := []testCase{
				{
					ConfigContent{},
					map[string]any{
						"content":  DownloadContentType(""),
						"filename": "",
						"url":      "",
					},
				},
				{
					ConfigContent{
						Node:               "test-node-01",
						Storage:            "test-storage-01",
						ContentType:        DownloadContentType_ISO,
						Filename:           "test-filename-01",
						DownloadUrl:        "test-url-01",
						Checksum:           "test-checksum-01",
						ChecksumAlgorithm:  ChecksumAlgorithm_MD5,
						Compression:        CompressionAlgorithm_GZIP,
						VerifyCertificates: new(true),
					},
					map[string]any{
						"content":             DownloadContentType_ISO,
						"filename":            "test-filename-01",
						"url":                 "test-url-01",
						"checksum":            "test-checksum-01",
						"checksum-algorithm":  ChecksumAlgorithm_MD5,
						"compression":         CompressionAlgorithm_GZIP,
						"verify-certificates": true,
					},
				},
				{
					ConfigContent{
						Node:               "test-node-01",
						Storage:            "test-storage-01",
						ContentType:        DownloadContentType_ISO,
						Filename:           "test-filename-01",
						DownloadUrl:        "test-url-01",
						Checksum:           "",
						ChecksumAlgorithm:  "",
						Compression:        "",
						VerifyCertificates: nil,
					},
					map[string]any{
						"content":  DownloadContentType_ISO,
						"filename": "test-filename-01",
						"url":      "test-url-01",
					},
				},
			}

			for _, test := range tests {
				mapped := test.config.mapToApiValues()
				assert.Equal(t, test.expected, mapped, "Unexpected outcome")
			}
		},
	)
}
