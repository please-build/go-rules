package packageinfo

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/packages"
)

func TestWritePackageInfo_Simple(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a simple package "foo"
	fooDir := filepath.Join(tmpDir, "foo")
	err := os.MkdirAll(fooDir, 0755)
	require.NoError(t, err)

	fooSrc := `package foo

import "fmt"

func Hello() {
	fmt.Println("hello")
}
`
	err = os.WriteFile(filepath.Join(fooDir, "foo.go"), []byte(fooSrc), 0644)
	require.NoError(t, err)

	imports := map[string]string{
		"module/foo": "foo/foo.a",
	}

	var buf bytes.Buffer
	err = WritePackageInfo(
		"module/foo",
		fooDir,
		imports,
		"",
		"",
		false,
		&buf,
	)
	require.NoError(t, err)

	var pkgs []*packages.Package
	err = json.Unmarshal(buf.Bytes(), &pkgs)
	require.NoError(t, err)

	expected := []*packages.Package{
		{
			ID:              "module/foo",
			Name:            "foo",
			PkgPath:         "module/foo",
			GoFiles:         []string{filepath.Join(fooDir, "foo.go")},
			CompiledGoFiles: []string{filepath.Join(fooDir, "foo.go")},
			ExportFile:      "foo/foo.a",
			Imports: map[string]*packages.Package{
				"fmt": {
					ID: "fmt",
				},
			},
		},
	}

	assert.Equal(t, expected, pkgs)
}

func TestWritePackageInfo_ExternalTest(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a simple package "foo" with only an external test file
	fooDir := filepath.Join(tmpDir, "foo")
	err := os.MkdirAll(fooDir, 0755)
	require.NoError(t, err)

	testSrc := `package foo_test

import (
	"testing"
	"module/foo"
)

func TestHello(t *testing.T) {
}
`
	err = os.WriteFile(filepath.Join(fooDir, "foo_test.go"), []byte(testSrc), 0644)
	require.NoError(t, err)

	imports := map[string]string{
		"module/foo/foo_test_lib": "foo/foo_test_lib.a",
	}

	var buf bytes.Buffer
	err = WritePackageInfo(
		"module/foo/foo_test_lib",
		fooDir,
		imports,
		"",
		"",
		true, // includeTests = true
		&buf,
	)
	require.NoError(t, err)

	var pkgs []*packages.Package
	err = json.Unmarshal(buf.Bytes(), &pkgs)
	require.NoError(t, err)

	expected := []*packages.Package{
		{
			ID:              "module/foo/foo_test_lib_test",
			Name:            "foo_test",
			PkgPath:         "module/foo/foo_test_lib_test",
			GoFiles:         []string{filepath.Join(fooDir, "foo_test.go")},
			CompiledGoFiles: []string{filepath.Join(fooDir, "foo_test.go")},
			ExportFile:      "foo/foo_test_lib.a",
			Imports: map[string]*packages.Package{
				"module/foo": {
					ID: "module/foo",
				},
				"testing": {
					ID: "testing",
				},
			},
		},
	}

	assert.Equal(t, expected, pkgs)
}

func TestWritePackageInfo_Subrepo(t *testing.T) {
	for _, tc := range []struct {
		name, importPath, dir, exportFile, expected string
	}{
		{
			name:       "module root",
			importPath: "example.com/mod",
			dir:        "pkg/linux_amd64/example.com/mod",
			exportFile: "pkg/linux_amd64/example.com/mod/mod.x",
			expected:   "third_party/go/example.com_mod/mod.x|pkg/linux_amd64/example.com/mod/mod.x",
		},
		{
			name:       "subpackage",
			importPath: "example.com/mod/a/b",
			dir:        "pkg/linux_amd64/example.com/mod/a/b",
			exportFile: "pkg/linux_amd64/example.com/mod/a/b/b.x",
			expected:   "third_party/go/example.com_mod/a/b/b.x|pkg/linux_amd64/example.com/mod/a/b/b.x",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			require.NoError(t, os.MkdirAll(tc.dir, 0755))
			require.NoError(t, os.WriteFile(filepath.Join(tc.dir, "x.go"), []byte("package x\n"), 0644))

			var buf bytes.Buffer
			imports := map[string]string{tc.importPath: tc.exportFile}
			require.NoError(t, WritePackageInfo(tc.importPath, tc.dir, imports, "third_party/go/example.com_mod", "example.com/mod", false, &buf))

			var pkgs []*packages.Package
			require.NoError(t, json.Unmarshal(buf.Bytes(), &pkgs))
			require.Len(t, pkgs, 1)
			assert.Equal(t, tc.expected, pkgs[0].ExportFile)
		})
	}
}
