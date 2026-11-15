package assets

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed static/*
var staticFiles embed.FS

func StaticFS() (fs.FS, error) {
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return nil, fmt.Errorf("create static filesystem: %w", err)
	}

	return staticFS, nil
}
