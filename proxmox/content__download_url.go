package proxmox

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func validate[S ~string](value S, values []S) error {
	if slices.Contains(values, value) {
		return nil
	}

	stringValues := make([]string, len(values))

	for idx, v := range values {
		stringValues[idx] = string(v)
	}

	return fmt.Errorf(
		"Invalid value for %s: %s. Use one of %s",
		reflect.TypeFor[S]().Name(),
		value,
		strings.Join(stringValues, ", "),
	)
}

// The checksum algorithm to be used to verify the integrity of a download.
type ChecksumAlgorithm string

const (
	ChecksumAlgorithm_MD5    ChecksumAlgorithm = "md5"
	ChecksumAlgorithm_SHA1   ChecksumAlgorithm = "sha1"
	ChecksumAlgorithm_SHA224 ChecksumAlgorithm = "sha224"
	ChecksumAlgorithm_SHA256 ChecksumAlgorithm = "sha256"
	ChecksumAlgorithm_SHA384 ChecksumAlgorithm = "sha384"
	ChecksumAlgorithm_SHA512 ChecksumAlgorithm = "sha512"
)

var checksumAlgorithms = []ChecksumAlgorithm{
	ChecksumAlgorithm_MD5,
	ChecksumAlgorithm_SHA1,
	ChecksumAlgorithm_SHA224,
	ChecksumAlgorithm_SHA256,
	ChecksumAlgorithm_SHA384,
	ChecksumAlgorithm_SHA512,
}

func (ca ChecksumAlgorithm) Validate() error {
	return validate(ca, checksumAlgorithms)
}

// The compression algorithm to be used to process a downloaded file.
type CompressionAlgorithm string

const (
	CompressionAlgorithm_LZO   CompressionAlgorithm = "lzo"
	CompressionAlgorithm_GZIP  CompressionAlgorithm = "gzip"
	CompressionAlgorithm_ZSTD  CompressionAlgorithm = "zstd"
	CompressionAlgorithm_BZIP2 CompressionAlgorithm = "bzip2"
)

var compressionAlgorithms = []CompressionAlgorithm{
	CompressionAlgorithm_LZO,
	CompressionAlgorithm_GZIP,
	CompressionAlgorithm_ZSTD,
	CompressionAlgorithm_BZIP2,
}

func (ca CompressionAlgorithm) Validate() error {
	return validate(ca, compressionAlgorithms)
}

// The type of content to download
type DownloadContentType string

const (
	DownloadContentType_ISO      DownloadContentType = "iso"
	DownloadContentType_TEMPLATE DownloadContentType = "vztempl"
	DownloadContentType_IMPORT   DownloadContentType = "import"
)

var downloadContentTypes = []DownloadContentType{
	DownloadContentType_ISO,
	DownloadContentType_TEMPLATE,
	DownloadContentType_IMPORT,
}

func (ca DownloadContentType) Validate() error {
	return validate(ca, downloadContentTypes)
}

// Configuration for content download.
type ConfigContent struct {
	Node               string
	Storage            string
	ContentType        DownloadContentType
	Filename           string
	DownloadUrl        string
	Checksum           string
	ChecksumAlgorithm  ChecksumAlgorithm
	Compression        CompressionAlgorithm
	VerifyCertificates *bool
}

func (c ConfigContent) mapToApiValues() map[string]any {
	mapped := map[string]any{
		"content":  c.ContentType,
		"filename": c.Filename,
		"url":      c.DownloadUrl,
	}

	if c.Checksum != "" {
		mapped["checksum"] = c.Checksum
	}
	if c.ChecksumAlgorithm != "" {
		mapped["checksum-algorithm"] = c.ChecksumAlgorithm
	}
	if c.Compression != "" {
		mapped["compression"] = c.Compression
	}
	if c.VerifyCertificates != nil {
		mapped["verify-certificates"] = *c.VerifyCertificates
	}

	return mapped
}

func (c ConfigContent) error(text string) error {
	return errors.New("the value of (" + text + ") may not be empty")
}

func (c ConfigContent) Validate() error {
	if c.Node == "" {
		return c.error("Node")
	}
	if c.Storage == "" {
		return c.error("Storage")
	}
	if c.ContentType == "" {
		return c.error("ContentType")
	}
	if c.Filename == "" {
		return c.error("Filename")
	}
	if c.DownloadUrl == "" {
		return c.error("DownloadUrl")
	}
	if c.Checksum != "" && c.ChecksumAlgorithm == "" {
		return errors.New(
			"'Checksum' option requires 'ChecksumAlgorithm' to also be set",
		)
	}
	if c.ContentType != "" {
		err := c.ContentType.Validate()
		if err != nil {
			return err
		}
	}
	if c.ChecksumAlgorithm != "" {
		err := c.ChecksumAlgorithm.Validate()
		if err != nil {
			return err
		}
	}
	if c.Compression != "" {
		err := c.Compression.Validate()
		if err != nil {
			return err
		}
	}
	return nil
}

// Download a file from a URL to a Proxmox storage location
func DownloadFromUrl(ctx context.Context, client *Client, config ConfigContent) (err error) {
	err = config.Validate()

	if err != nil {
		return
	}

	_, err = client.PostWithTask(
		ctx,
		config.mapToApiValues(),
		"/nodes/"+config.Node+"/storage/"+config.Storage+"/download-url",
	)

	return
}
