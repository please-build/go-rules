package packageinfo

import (
	"encoding/json"
	"fmt"
	"go/build"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// WriteModuleInfo writes a series of package info files to the given file.
func WriteModuleInfo(importPath string, srcRoot, importconfig string, installPkgs []string, w io.Writer) error {
	// Discover all Go files in the module
	goFiles := map[string][]string{}

	walkDirFunc := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		} else if name := d.Name(); name == "testdata" {
			return filepath.SkipDir // Don't descend into testdata
		} else if strings.HasSuffix(name, ".go") && (!strings.HasSuffix(name, "_test.go")) {
			dir := filepath.Dir(path)
			goFiles[dir] = append(goFiles[dir], path)
		}
		return nil
	}
	// Check install packages first
	for _, pkg := range installPkgs {
		if strings.Contains(pkg, "...") {
			pkg = strings.TrimSuffix(pkg, "...")
			if err := filepath.WalkDir(filepath.Join(srcRoot, pkg), walkDirFunc); err != nil {
				return fmt.Errorf("failed to read module dir: %w", err)
			}
		} else {
			dir := filepath.Join(srcRoot, pkg)
			goFiles[dir] = append(goFiles[dir], filepath.Join(srcRoot, pkg))
		}
	}
	if len(installPkgs) == 0 {
		if err := filepath.WalkDir(srcRoot, walkDirFunc); err != nil {
			return fmt.Errorf("failed to read module dir: %w", err)
		}
	}
	imports, err := loadImportConfig(importconfig)
	if err != nil {
		return fmt.Errorf("failed to read importconfig: %w", err)
	}

	pkgs := make([]*packages.Package, 0, len(goFiles))
	for dir := range goFiles {
		pkgDir := strings.TrimPrefix(strings.TrimPrefix(dir, srcRoot), "/")
		bpkg, err := buildPackage(filepath.Join(importPath, pkgDir), dir)
		if _, ok := err.(*build.NoGoError); ok {
			continue // Don't really care, this happens sometimes for modules
		} else if err != nil {
			return fmt.Errorf("failed to import directory %s: %w", dir, err)
		}
		// Don't include tests for the stdlib; packages with external tests would get renamed and then
		// dropped below since they'd no longer match the importconfig.
		includeTests := importPath != ""
		pkgs = append(pkgs, FromBuildPackageForModule(bpkg, imports[bpkg.ImportPath], includeTests))
	}
	// If we're doing the stdlib, limit it to just things in the importconfig (i.e. no cmd/ packages)
	pkgs = slices.DeleteFunc(pkgs, func(pkg *packages.Package) bool {
		_, present := imports[pkg.PkgPath]
		return !present
	})

	// Vendor packages. They aren't identified by the original imports but we know what they are now.
	vendorised := map[string]*packages.Package{}
	for _, pkg := range pkgs {
		if after, ok := strings.CutPrefix(pkg.PkgPath, "vendor/"); ok {
			vendorised[after] = pkg
		}
	}
	for _, pkg := range pkgs {
		for k := range pkg.Imports {
			if v, present := vendorised[k]; present {
				pkg.Imports[k] = v
			}
		}
	}
	// Ensure output is deterministic
	sort.Slice(pkgs, func(i, j int) bool {
		return pkgs[i].ID < pkgs[j].ID
	})
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(pkgs)
}

// loadImportConfig reads the given importconfig file and produces a map of package name -> export path
func loadImportConfig(filename string) (map[string]string, error) {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(b), "\n")
	m := make(map[string]string, len(lines))
	for _, line := range lines {
		if after, ok := strings.CutPrefix(line, "packagefile "); ok {
			pkg, exportFile, found := strings.Cut(after, "=")
			if !found {
				return nil, fmt.Errorf("unknown syntax for line: %s", line)
			}
			m[pkg] = exportFile
		}
	}
	return m, nil
}

// FromBuildPackageForModule creates a packages Package from a build Package for a module.
// If includeTests is set, test files and imports are merged in and packages with external tests
// get a "_test" suffix on their ID and name; otherwise only the non-test package is described.
func FromBuildPackageForModule(bpkg *build.Package, exportFile string, includeTests bool) *packages.Package {
	allFiles := bpkg.GoFiles
	allImports := bpkg.Imports
	hasExternalTests := false
	if includeTests {
		allFiles = slices.Concat(bpkg.GoFiles, bpkg.TestGoFiles, bpkg.XTestGoFiles)
		allImports = slices.Concat(bpkg.Imports, bpkg.TestImports, bpkg.XTestImports)
		hasExternalTests = len(bpkg.XTestGoFiles) > 0 || len(bpkg.XTestImports) > 0
	}

	goFiles := make([]string, len(allFiles))
	for i, file := range allFiles {
		goFiles[i] = filepath.Join(bpkg.Dir, file)
	}

	imports := make(map[string]*packages.Package, len(allImports))
	for _, imp := range allImports {
		imports[imp] = &packages.Package{ID: imp, PkgPath: imp}
	}

	name := bpkg.Name
	id := bpkg.ImportPath
	if hasExternalTests {
		// In please we may have an external test target and an internal test within the same please package.
		// To ensure they have different go package import paths we appending to the name and id.
		name += "_test"
		id += "_test"
	}
	return &packages.Package{
		ID:              id,
		Name:            name,
		PkgPath:         id,
		GoFiles:         goFiles,
		CompiledGoFiles: goFiles,
		OtherFiles:      slices.Concat(bpkg.CFiles, bpkg.CXXFiles, bpkg.MFiles, bpkg.HFiles, bpkg.SFiles, bpkg.SwigFiles, bpkg.SwigCXXFiles, bpkg.SysoFiles),
		EmbedPatterns:   bpkg.EmbedPatterns,
		Imports:         imports,
		ExportFile:      exportFile,
	}
}
