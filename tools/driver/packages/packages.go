package packages

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go/build"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/peterebden/go-cli-init/v5/logging"
	"github.com/please-build/go-rules/tools/please_go/packageinfo"
	"golang.org/x/sync/errgroup"
	"golang.org/x/term"
	"golang.org/x/tools/go/packages"
)

var log = logging.MustGetLogger()

// DriverRequest is copied from go/packages; it's the format of config that we get on stdin.
type DriverRequest struct {
	Mode       packages.LoadMode `json:"mode"`
	Env        []string          `json:"env"`
	BuildFlags []string          `json:"build_flags"`
	Tests      bool              `json:"tests"`
	Overlay    map[string][]byte `json:"overlay"`
}

// DriverResponse is copied from go/packages; it's our response about packages we've loaded.
type DriverResponse struct {
	NotHandled bool
	Sizes      *types.StdSizes
	Roots      []string `json:",omitempty"`
	Packages   []*packages.Package
}

// Load reads a set of packages and returns information about them.
// Most of the request structure isn't honoured at the moment.
func Load(req *DriverRequest, files []string) (*DriverResponse, error) {
	// If there are no files provided, do nothing.
	if len(files) == 0 {
		return &DriverResponse{NotHandled: true}, nil
	}
	// We need to find the plz repo that we need to be in (we might be invoked from outside it)
	// For now we're assuming they're all in the same repo (which is probably reasonable) and just
	// take the first one as indicative (which is maybe less so).
	for i, file := range files {
		file, err := filepath.Abs(file)
		if err != nil {
			return nil, err
		}
		files[i] = file
	}
	// Inputs can be either files or directories; here we turn them all into files.
	files, err := directoriesToFiles(files, req.Tests)
	if err != nil {
		return nil, err
	} else if len(files) == 0 {
		// Not obvious that this really is an error case.
		log.Warning("No Go files found in initial query")
		return &DriverResponse{NotHandled: true}, nil
	} else if err := os.Chdir(filepath.Dir(files[0])); err != nil {
		return nil, err
	}
	reporoot := exec.Command("plz", "query", "reporoot")
	reporoot.Stderr = &bytes.Buffer{}
	root, err := reporoot.Output()
	if err != nil {
		return nil, handleSubprocessErr(reporoot, err)
	}
	rootpath := strings.TrimSpace(string(root))
	if err := os.Chdir(rootpath); err != nil {
		return nil, err
	}
	// Now turn these back into the set of original directories; we use these to determine roots later
	dirs := map[string]struct{}{}
	for _, file := range files {
		rel, err := filepath.Rel(rootpath, filepath.Dir(file))
		if err == nil {
			dirs[rel] = struct{}{}
		}
	}
	pkgs, err := loadPackageInfo(files, req.Mode)
	if err != nil {
		return nil, err
	}
	return packagesToResponse(rootpath, pkgs, dirs)
}

// LoadOffline is like Load but rather than querying plz to find the file to load, it just
// walks a file tree looking for pkg_info.json files.
func LoadOffline(req *DriverRequest, searchDir string, files []string) (*DriverResponse, error) {
	pkgs := []*packages.Package{}
	if err := filepath.WalkDir(searchDir, func(path string, d fs.DirEntry, err error) error {
		lpkgs := []*packages.Package{}
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "pkg_info.json") {
			return err
		} else if b, err := os.ReadFile(path); err != nil {
			return fmt.Errorf("failed to read %s: %w", path, err)
		} else if err := json.Unmarshal(b, &lpkgs); err != nil {
			return fmt.Errorf("failed to decode %s: %w", path, err)
		}
		for _, pkg := range lpkgs {
			if _, after, found := strings.Cut(pkg.ExportFile, "|"); found {
				pkg.ExportFile = after
			}
			pkg.GoFiles = pkg.CompiledGoFiles
		}
		pkgs = append(pkgs, lpkgs...)
		return nil
	}); err != nil {
		return nil, err
	}
	dirs := map[string]struct{}{}
	for _, file := range files {
		// Inputs that are files need to get turned into their package directory
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			file = filepath.Dir(file)
		}
		dirs[file] = struct{}{}
	}
	log.Debug("Generating response for %s", dirs)
	return packagesToResponse(searchDir, pkgs, dirs)
}

func packagesToResponse(rootpath string, pkgs []*packages.Package, dirs map[string]struct{}) (*DriverResponse, error) {
	// Build the set of root packages
	seenRoots := map[string]struct{}{}
	roots := []string{}
	seenRuntime := false
	for _, pkg := range pkgs {
		if _, present := dirs[filepath.Dir(pkg.ExportFile)]; present {
			if _, present := seenRoots[pkg.ID]; !present {
				seenRoots[pkg.ID] = struct{}{}
				roots = append(roots, pkg.ID)
			}
			continue
		}
		for _, file := range pkg.GoFiles {
			if _, present := dirs[filepath.Dir(file)]; present {
				if _, present := seenRoots[pkg.ID]; !present {
					seenRoots[pkg.ID] = struct{}{}
					roots = append(roots, pkg.ID)
				}
			}
			if pkg.ID == "runtime" {
				seenRuntime = true
			}
		}
	}
	// Make all file paths absolute. Useful absolute paths cannot exist in build actions so we
	// need to rebuild here.
	log.Debug("Checking for file locations...")
	for _, pkg := range pkgs {
		for i, file := range pkg.GoFiles {
			// This is pretty awkward; we need to try to figure out where these files exist now,
			// which isn't particularly clear to the build actions that generated them.
			pkg.GoFiles[i] = findFile(rootpath, file)
		}
		pkg.CompiledGoFiles = pkg.GoFiles
		pkg.ExportFile = filepath.Join(rootpath, pkg.ExportFile)
		for i, file := range pkg.EmbedFiles {
			pkg.EmbedFiles[i] = findFile(rootpath, file)
		}
		for i, pattern := range pkg.EmbedPatterns {
			pkg.EmbedPatterns[i] = findFilePattern(rootpath, pattern)
		}

	}
	if !seenRuntime {
		// Handle stdlib imports if we didn't already find them
		// TODO(peterebden): Get rid of loading stdlib here once we do v2 and require it to be
		//                   explicitly defined as a build rule
		stdlib, err := loadStdlibPackages()
		if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, stdlib...)
	}
	// The same package can be reported by several pkg_info files (every target's file includes its
	// transitive deps) and by the stdlib listing above. go/packages rejects duplicate IDs, so keep
	// only the first occurrence of each.
	seenIDs := map[string]struct{}{}
	pkgs = slices.DeleteFunc(pkgs, func(pkg *packages.Package) bool {
		_, dup := seenIDs[pkg.ID]
		seenIDs[pkg.ID] = struct{}{}
		return dup
	})
	log.Debug("Built package set")
	return &DriverResponse{
		Sizes: &types.StdSizes{
			// These are obviously hardcoded. To worry about later.
			WordSize: 8,
			MaxAlign: 8,
		},
		Packages: pkgs,
		Roots:    roots,
	}, nil
}

func plz(args ...string) *exec.Cmd {
	cmd := exec.Command("plz", args...)
	if term.IsTerminal(int(os.Stderr.Fd())) {
		cmd.Stderr = &bytes.Buffer{}
	} else {
		cmd.Stderr = os.Stderr
	}
	return cmd
}

func findFile(rootpath, file string) string {
	if pathExists(file) {
		return filepath.Join(rootpath, file)
	} else if path := filepath.Join(rootpath, "plz-out/subrepos", file); pathExists(path) {
		return path
	} else if path := filepath.Join(rootpath, "plz-out/gen", file); pathExists(path) {
		return path
	}
	return filepath.Join(rootpath, file)
}

func findFilePattern(rootpath, pattern string) string {
	if matches, err := filepath.Glob(filepath.Join(rootpath, pattern)); err != nil && len(matches) > 0 {
		return filepath.Join(rootpath, pattern)
	} else if matches, err := filepath.Glob(filepath.Join(rootpath, "plz-out/subrepos", pattern)); err != nil && len(matches) > 0 {
		return filepath.Join(rootpath, "plz-out/subrepos", pattern)
	} else if matches, err := filepath.Glob(filepath.Join(rootpath, "plz-out/gen", pattern)); err != nil && len(matches) > 0 {
		return filepath.Join(rootpath, "plz-out/gen", pattern)
	}
	return filepath.Join(rootpath, pattern)
}

// linkObjLabel is the label our build rules put on targets that output objects for the linker.
// Versions of the rules that don't separate those from the export data don't have it.
const linkObjLabel = "go_linkobj"

// loadPackageInfo loads all the package information by executing Please.
// A cooler way of handling this in future would be to do this in-process; for that we'd
// need to define the SDK we keep talking about as a supported programmatic interface.
func loadPackageInfo(files []string, mode packages.LoadMode) ([]*packages.Package, error) {
	if len(files) == 0 {
		return []*packages.Package{}, nil
	}

	exportData := (mode & packages.NeedExportFile) != 0

	// Pipes for whatinputs -> [deps, filter]
	whatinputsR, whatinputsW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	depsInR, depsInW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	filterInR, filterInW, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	// Pipes for [deps, filter] -> build
	depsOutR, depsOutW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	filterOutR, filterOutW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	buildInR, buildInW, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	// Pipes for whatinputs -> exports -> build (only used if we need export data)
	exportsInR, exportsInW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	exportsOutR, exportsOutW, err := os.Pipe()
	if err != nil {
		return nil, err
	}

	whatinputs := plz("query", "whatinputs", "--ignore_unknown", "--hidden", "-")
	whatinputs.Stdin = strings.NewReader(strings.Join(files, "\n"))
	whatinputs.Stdout = whatinputsW

	args := []string{"-", "--hidden", "-i", "go_pkg_info", "-i", "go_src"}
	if exportData {
		args = append(args, "-i", "go")
	}
	// N.B. We can't exclude the linker objects here, we need to walk through them to find all the dependencies.
	deps := plz(append([]string{"query", "deps"}, args...)...)
	deps.Stdin = depsInR
	deps.Stdout = depsOutW

	if exportData {
		// Leave out anything that's only of interest to the linker.
		args = append(args, "-e", linkObjLabel)
	}
	filter := plz(append([]string{"query", "filter"}, args...)...)
	filter.Stdin = filterInR
	filter.Stdout = filterOutW

	exports := plz("query", "filter", "-", "--hidden", "-i", linkObjLabel)
	exports.Stdin = exportsInR
	exports.Stdout = exportsOutW

	build := plz("build", "-")
	build.Stdin = buildInR
	build.Stdout = &bytes.Buffer{}

	if err := whatinputs.Start(); err != nil {
		return nil, err
	} else if err := deps.Start(); err != nil {
		return nil, err
	} else if err := filter.Start(); err != nil {
		return nil, err
	} else if err := build.Start(); err != nil {
		return nil, err
	}
	if exportData {
		if err := exports.Start(); err != nil {
			return nil, err
		}
	}

	if exportData {
		// Duplicate whatinputs output to deps, filter and exports
		rootsR, rootsW := io.Pipe()
		go func() {
			defer depsInW.Close()
			defer rootsW.Close()
			defer exportsInW.Close()
			io.Copy(io.MultiWriter(depsInW, rootsW, exportsInW), whatinputsR)
		}()
		// Deps goes via filter as well in this case, to remove the linker objects from it
		mergeLines(filterInW, rootsR, depsOutR)
		mergeLines(buildInW, filterOutR, exportTargets(exportsOutR))
	} else {
		// Duplicate whatinputs output to deps and filter
		go func() {
			defer depsInW.Close()
			defer filterInW.Close()
			io.Copy(io.MultiWriter(depsInW, filterInW), whatinputsR)
		}()
		// Merge deps and filter outputs to build input
		mergeLines(buildInW, depsOutR, filterOutR)
	}

	log.Debug("Waiting for plz query whatinputs...")
	if err := whatinputs.Wait(); err != nil {
		return nil, handleSubprocessErr(whatinputs, err)
	}
	whatinputsW.Close()

	log.Debug("Waiting for plz query deps...")
	if err := deps.Wait(); err != nil {
		return nil, handleSubprocessErr(deps, err)
	}
	depsOutW.Close()

	log.Debug("Waiting for plz query filter...")
	if err := filter.Wait(); err != nil {
		return nil, handleSubprocessErr(filter, err)
	}
	filterOutW.Close()

	if exportData {
		log.Debug("Waiting for plz query filter for exports...")
		if err := exports.Wait(); err != nil {
			return nil, handleSubprocessErr(exports, err)
		}
	}
	exportsOutW.Close()

	log.Debug("Waiting for plz build...")
	if err := build.Wait(); err != nil {
		return nil, handleSubprocessErr(build, err)
	}

	whatinputsR.Close()
	depsInR.Close()
	filterInR.Close()
	depsOutR.Close()
	filterOutR.Close()
	buildInR.Close()
	exportsInR.Close()
	exportsOutR.Close()

	// Now we can read all the package info files from the build process' stdout.
	return loadPackageInfoFiles(strings.Fields(strings.TrimSpace(build.Stdout.(*bytes.Buffer).String())))
}

// mergeLines copies lines from all the given readers to a writer in the background, and closes it once they're all done.
func mergeLines(w io.WriteCloser, rs ...io.Reader) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	wg.Add(len(rs))
	for _, r := range rs {
		go func() {
			defer wg.Done()
			scanner := bufio.NewScanner(r)
			for scanner.Scan() {
				mu.Lock()
				w.Write(scanner.Bytes())
				w.Write([]byte{'\n'})
				mu.Unlock()
			}
		}()
	}
	go func() {
		wg.Wait()
		w.Close()
	}()
}

// exportTargets reads a series of targets and returns those providing export data for any that are compile rules.
// Dependencies on other packages go via these already, but nothing refers to them for the packages we were asked about.
func exportTargets(r io.Reader) io.Reader {
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			if before, ok := strings.CutSuffix(strings.TrimSpace(scanner.Text()), "compile"); ok {
				fmt.Fprintf(pw, "%sexport\n", before)
			}
		}
	}()
	return pr
}

// loadPackageInfoFiles loads the given set of package info files
func loadPackageInfoFiles(paths []string) ([]*packages.Package, error) {
	log.Debug("Loading plz package info files...")
	pkgs := []*packages.Package{}
	var lock sync.Mutex
	var g errgroup.Group
	g.SetLimit(8) // arbitrary limit since we're doing I/O
	for _, file := range paths {
		file := file
		if !strings.HasSuffix(file, ".json") {
			continue // Ignore all the various Go sources etc.
		}
		log.Debug("Package file: %s", file)
		g.Go(func() error {
			f, err := os.Open(file)
			if err != nil {
				return err
			}
			defer f.Close()
			lpkgs := []*packages.Package{}
			if err := json.NewDecoder(f).Decode(&lpkgs); err != nil {
				return fmt.Errorf("failed to decode package info from %s: %s", file, err)
			}
			// Update the ExportFile paths to include the generated prefix
			for _, pkg := range lpkgs {
				// Undo the hack from packageinfo.go
				before, _, _ := strings.Cut(pkg.ExportFile, "|")
				pkg.ExportFile = filepath.Join("plz-out/gen", before)
				pkg.CompiledGoFiles = pkg.GoFiles
			}
			lock.Lock()
			defer lock.Unlock()
			pkgs = append(pkgs, lpkgs...)
			return nil
		})
	}
	return pkgs, g.Wait()
}

// loadStdlibPackages returns all the packages from the Go stdlib.
// TODO(peterebden): This is very much temporary, we should ideally be able to get this from
// a plz target as well (especially for go_toolchain)
func loadStdlibPackages() ([]*packages.Package, error) {
	// We just list the entire stdlib set, it's not worth trying to filter it right now.
	log.Debug("Loading stdlib packages...")
	goTool := "go"
	// This is a hack to try to closer match what various plz things do.
	// As noted above, this will go away once we move everything to go_toolchain / go_stdlib.
	if env := os.Getenv("TOOLS_GO"); env != "" {
		goTool = env
	}
	cmd := exec.Command(goTool, "list", "-json", "std")
	cmd.Stderr = &bytes.Buffer{}
	cmd.Stdout = &bytes.Buffer{}
	if err := cmd.Run(); err != nil {
		return nil, handleSubprocessErr(cmd, err)
	}
	pkgs := []*packages.Package{}
	d := json.NewDecoder(cmd.Stdout.(*bytes.Buffer))
	for {
		pkg := &build.Package{}
		if err := d.Decode(pkg); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, packageinfo.FromBuildPackageForModule(pkg, "", false))
	}
	return pkgs, nil
}

func handleSubprocessErr(cmd *exec.Cmd, err error) error {
	if buf, ok := cmd.Stderr.(*bytes.Buffer); ok {
		return fmt.Errorf("%s Stdout:\n%s", err, buf.String())
	}
	// If it's not a buffer, it was probably stderr, so the user has already seen it.
	return err
}

// directoriesToFiles expands any directories in the given list to files in that directory.
func directoriesToFiles(in []string, includeTests bool) ([]string, error) {
	files := make([]string, 0, len(in))
	experimentalCmd := plz("query", "config", "parse.ExperimentalDir")
	experimentalDir, err := experimentalCmd.Output()
	if err != nil {
		return nil, handleSubprocessErr(experimentalCmd, err)
	}

	for _, x := range in {
		if strings.HasSuffix(x, "/...") {
			// We could turn this into a `/...` style thing for plz but we also need to know the
			// directories later to populate the roots correctly.
			if err := filepath.WalkDir(strings.TrimSuffix(x, "/..."), func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.Name() == "plz-out" || d.Name() == strings.TrimSpace(string(experimentalDir)) {
					return filepath.SkipDir
				}
				if strings.HasSuffix(path, ".go") && (d.Type()&fs.ModeSymlink) == 0 {
					files = append(files, path)
				}
				return nil
			}); err != nil {
				return nil, err
			}
		} else if info, err := os.Stat(x); err != nil {
			return nil, err
		} else if info.IsDir() {
			for _, f := range allGoFilesInDir(x, includeTests) {
				files = append(files, filepath.Join(x, f))
			}
		} else {
			files = append(files, x)
		}
	}
	return files, nil
}

// allGoFilesInDir returns all the files ending in a particular suffix in a given directory.
func allGoFilesInDir(dirname string, includeTests bool) []string {
	entries, err := os.ReadDir(dirname)
	if err != nil {
		log.Error("Failed to read directory %s: %s", dirname, err)
		return nil
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if name := entry.Name(); strings.HasSuffix(name, ".go") && (includeTests || !strings.HasSuffix(name, "_test.go")) {
			files = append(files, name)
		}
	}
	return files
}

func pathExists(filename string) bool {
	_, err := os.Lstat(filename)
	return err == nil
}
