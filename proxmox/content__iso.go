package proxmox

import (
	"context"
	"errors"
)

type ConfigContent_Iso struct {
	Checksum          string
	ChecksumAlgorithm string
	DownloadUrl       string
	Filename          string
	Node              string
	Storage           string
}

func (content ConfigContent_Iso) error(text string) error {
	return errors.New("the value of (" + text + ") may not be empty")
}

func (content ConfigContent_Iso) mapToApiValues() map[string]interface{} {
	return map[string]interface{}{
		"checksum-algorithm": content.ChecksumAlgorithm,
		"checksum":           content.Checksum,
		"content":            "iso",
		"filename":           content.Filename,
		"storage":            content.Storage,
		"url":                content.DownloadUrl,
	}
}

// Return an error if the one of the values is empty.
func (content ConfigContent_Iso) Validate() (err error) {
	if content.Node == "" {
		return content.error("Node")
	}
	if content.Storage == "" {
		return content.error("Storage")
	}
	if content.DownloadUrl == "" {
		return content.error("URL")
	}
	if content.Filename == "" {
		return content.error("Filename")
	}
	return
}

// Download an Iso file from a given URL.
// https://pve.proxmox.com/pve-docs/api-viewer/#/nodes/{node}/storage/{storage}/download-url
func DownloadIsoFromUrl(ctx context.Context, client *Client, content ConfigContent_Iso) error {
	return DownloadFromURL(
		ctx,
		client,
		ConfigContent{
			Node:              content.Node,
			Storage:           content.Storage,
			ContentType:       DownloadContentType_ISO,
			Filename:          content.Filename,
			DownloadUrl:       content.DownloadUrl,
			Checksum:          content.Checksum,
			ChecksumAlgorithm: ChecksumAlgorithm(content.ChecksumAlgorithm),
		},
	)
}
