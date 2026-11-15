package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/a-h/templ"
)

// Embedded assets cannot change during the lifetime of the process.
var assetPaths = sync.OnceValue(func() map[string]string {
	staticFS, err := StaticFS()
	if err != nil {
		panic(err)
	}
	paths, err := hashedAssetPaths(staticFS)
	if err != nil {
		panic(fmt.Errorf("hash embedded static assets: %w", err))
	}
	return paths
})

// URL returns a cache-busted URL for an embedded static asset.
func URL(name string) templ.SafeURL {
	name = strings.TrimPrefix(name, "/")
	if path, ok := assetPaths()[name]; ok {
		return templ.SafeURL(path)
	}
	return templ.SafeURL("/static/" + name)
}

func hashedAssetPaths(staticFS fs.FS) (map[string]string, error) {
	paths := make(map[string]string)

	err := fs.WalkDir(staticFS, ".", func(filePath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return nil
		}

		body, err := fs.ReadFile(staticFS, filePath)
		if err != nil {
			return err
		}

		sum := sha256.Sum256(body)
		hash := hex.EncodeToString(sum[:])[:12]
		paths[filePath] = fmt.Sprintf("/static/%s?v=%s", filePath, hash)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return paths, nil
}
