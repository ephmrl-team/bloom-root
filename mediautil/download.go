package mediautil

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/ephmrl-team/bloom-root/domain"
)

func ResolveDownloadDestination(root string, attachment domain.MediaAttachment, destinationPath string) (string, bool, error) {
	destination := strings.TrimSpace(destinationPath)
	if destination == "" {
		destination = filepath.Join(root, "media-cache", attachment.ID, SanitizeFilename(attachment.Name))
		info, err := os.Stat(destination)
		if err == nil {
			return destination, info.Mode().IsRegular() && info.Size() == attachment.Size, nil
		}
		if !os.IsNotExist(err) {
			return "", false, err
		}
		return destination, false, nil
	}
	if info, err := os.Stat(destination); err == nil && info.IsDir() {
		return "", false, domain.ErrInvalidMedia
	}
	return destination, false, nil
}
