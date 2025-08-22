package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// Acquisition represents the Acquisition schema from the OpenAPI specification
type Acquisition struct {
	Location string `json:"location,omitempty"` // Resource location.
	Name string `json:"name,omitempty"` // Resource Name.
	Tags map[string]interface{} `json:"tags,omitempty"` // Resource tags.
	TypeField string `json:"type,omitempty"` // Resource type.
	Id string `json:"id,omitempty"` // Resource ID.
}

// AcquisitionProperties represents the AcquisitionProperties schema from the OpenAPI specification
type AcquisitionProperties struct {
	Susbcriptionid string `json:"susbcriptionid,omitempty"` // ID of the subscription associated with the page BLOB.
	Acquisitionid string `json:"acquisitionid,omitempty"` // The ID of page BLOB acquisition.
	Blob string `json:"blob,omitempty"` // The name of the page BLOB.
	Container string `json:"container,omitempty"` // The container associated with the page BLOB.
	Filepath string `json:"filePath,omitempty"` // The file path of the page BLOB file on storage cluster.
	Maximumblobsize int64 `json:"maximumblobsize,omitempty"` // The maximum size of the page BLOB.
	Status string `json:"status,omitempty"` // The status of page BLOB acquisition.
	Storageaccount string `json:"storageaccount,omitempty"` // The storage account that holds the page BLOB.
}
