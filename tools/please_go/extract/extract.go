package extract

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/peterebden/ar"
)

// ExportInfo reads export info from a tree of Go object files and writes them to a corresponding tree.
// This is basically taking the __.PKGDEF out of it and writing it into a new entry.
func ExportInfo(input, output, exportConfigOut, pkg string) error {
	var exportConfig strings.Builder
	if err := filepath.WalkDir(input, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		} else if entry.IsDir() || !strings.HasSuffix(path, ".a") {
			return nil
		}
		relPath, err := filepath.Rel(input, path)
		if err != nil {
			return err
		}
		importPath := strings.TrimSuffix(relPath, ".a")
		_, packageName, _ := strings.Cut(importPath, "/") // Trim off the leading os_arch directory
		out := filepath.Join(output, importPath) + ".x"
		fmt.Fprintf(&exportConfig, "packagefile %s=%s/%s\n", packageName, pkg, out)
		if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
			return err
		}
		return extractExportInfo(path, out)
	}); err != nil {
		return err
	}
	return os.WriteFile(exportConfigOut, []byte(exportConfig.String()), 0644)
}

// extractExportInfo extracts the export info from one file and writes it to another.
func extractExportInfo(from, to string) error {
	f, err := os.Open(from)
	if err != nil {
		return err
	}
	defer f.Close()
	r := ar.NewReader(f)
	for {
		hdr, err := r.Next()
		if err != nil {
			if err == io.EOF {
				return fmt.Errorf("no __.PKGDEF entry in %s", from)
			}
			return err
		}
		if hdr.Name == "__.PKGDEF" {
			f2, err := os.Create(to)
			if err != nil {
				return err
			}
			defer f2.Close()
			w := ar.NewWriter(f2)
			if err := w.WriteGlobalHeader(); err != nil {
				return err
			} else if err := w.WriteHeader(hdr); err != nil {
				return err
			}
			_, err = io.Copy(w, r)
			return err
		}
	}
}
