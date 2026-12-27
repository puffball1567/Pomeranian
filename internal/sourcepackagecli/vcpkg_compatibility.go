package sourcepackagecli

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcepackages"
)

func (o vcpkgOptions) saveCompatibility(ctx context.Context, directory string, output io.Writer) error {
	project := o.project
	if !o.projectSpecified && o.manifest != "" {
		project = filepath.Join(directory, "pomec.json")
	}
	c, err := projectconfig.Read(project)
	if err != nil && (o.projectSpecified || !errors.Is(err, fs.ErrNotExist)) {
		return err
	}
	return sourcepackages.SaveVcpkg(ctx, directory, o.triplet, c.Native.Compatibility, output)
}
