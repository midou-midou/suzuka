package api

import (
	"context"
	"net/url"
)

// The command palette's project files and the more menu's prompt apps
// (workspaceApiClient.ts, promptAppsApiClient.ts).

// PalFileNode is FileTreeNode: a file or a directory with its children.
type PalFileNode struct {
	Name     string        `json:"name"`
	Path     string        `json:"path"`
	Type     string        `json:"type"` // file | directory
	Children []PalFileNode `json:"children,omitempty"`
}

// PalWorkspaceFiles is GET /api/workspaces/:id/files.
type PalWorkspaceFiles struct {
	Files         []PalFileNode `json:"files"`
	WorkspacePath string        `json:"workspacePath"`
}

// PalWorkspaceFiles lists a workspace's file tree, as the workspace dock
// loads it.
func (c *Client) PalWorkspaceFiles(ctx context.Context, id string, showHidden bool) (*PalWorkspaceFiles, error) {
	path := "/api/workspaces/" + url.PathEscape(id) + "/files"
	if showHidden {
		path += "?showHiddenFiles=true"
	}
	var out PalWorkspaceFiles
	if err := c.do(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PalPromptApp is the part of PromptApp the menus and shortcuts read.
type PalPromptApp struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Icon         *string `json:"icon"`
	Enabled      bool    `json:"enabled"`
	Shortcut     *string `json:"shortcut"`
	WindowWidth  *int    `json:"windowWidth"`
	WindowHeight *int    `json:"windowHeight"`
	SortOrder    float64 `json:"sortOrder"`
}

// PalPromptApps is GET /api/prompt-apps.
func (c *Client) PalPromptApps(ctx context.Context) ([]PalPromptApp, error) {
	var out []PalPromptApp
	if err := c.do(ctx, "GET", "/api/prompt-apps", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
