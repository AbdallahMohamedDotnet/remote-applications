// File Manager's host backend exposes file routes through a fixed program
// executed in the project container.
package main

import (
	"futrx.local/catalog/applications/file-manager/backend/internal/archives"
	"futrx.local/catalog/applications/file-manager/backend/internal/config"
	"futrx.local/catalog/applications/file-manager/backend/internal/containerio"
	"futrx.local/catalog/applications/file-manager/backend/internal/files"

	"github.com/futrx-com/remote.futrx.com/pkg/applications/rpc"
)

func main() {
	downloads := archives.NewDownloads(config.MaxConcurrentArchives, config.ArchiveTimeout)
	rpc.Serve(files.New(containerio.Run, downloads))
}
