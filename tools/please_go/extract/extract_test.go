package extract_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/peterebden/ar"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/please-build/go-rules/tools/please_go/extract"
)

type entry struct {
	Name, Contents string
}

func TestExportInfo(t *testing.T) {
	t.Chdir(t.TempDir())
	// One even-length and one odd-length entry, since ar pads the latter.
	writeArchive(t, "std/pkg/linux_amd64/fmt.a", entry{"__.PKGDEF", "fmt!"}, entry{"_go_.o", "object"})
	writeArchive(t, "std/pkg/linux_amd64/net/http.a", entry{"__.PKGDEF", "http!"}, entry{"_go_.o", "object"}, entry{"asm.o", "more"})
	// Export data doesn't have to be the first entry. The odd-length entry before it checks that padding is skipped.
	writeArchive(t, "std/pkg/linux_amd64/os.a", entry{"_go_.o", "object!"}, entry{"__.PKGDEF", "os!"})
	// This isn't an archive so should be ignored (e.g. we get one of these with -buildmode=shared)
	require.NoError(t, os.WriteFile("std/pkg/linux_amd64/libstd.so", []byte("not an archive"), 0644))

	require.NoError(t, extract.ExportInfo("std/pkg", "std/pkg_export", "std/std.exportconfig", "third_party/go"))

	assert.Equal(t, []entry{{"__.PKGDEF", "fmt!"}}, readArchive(t, "std/pkg_export/linux_amd64/fmt.x"))
	assert.Equal(t, []entry{{"__.PKGDEF", "http!"}}, readArchive(t, "std/pkg_export/linux_amd64/net/http.x"))
	assert.Equal(t, []entry{{"__.PKGDEF", "os!"}}, readArchive(t, "std/pkg_export/linux_amd64/os.x"))
	assert.NoFileExists(t, "std/pkg_export/linux_amd64/libstd.so")

	config, err := os.ReadFile("std/std.exportconfig")
	require.NoError(t, err)
	assert.Equal(t, `packagefile fmt=third_party/go/std/pkg_export/linux_amd64/fmt.x
packagefile net/http=third_party/go/std/pkg_export/linux_amd64/net/http.x
packagefile os=third_party/go/std/pkg_export/linux_amd64/os.x
`, string(config))
}

func TestExportInfoUncleanInput(t *testing.T) {
	// This tests a couple of cases where the inputs are not clean filepaths (i.e. not as filepath.Clean would output).
	t.Chdir(t.TempDir())
	writeArchive(t, "pkg/linux_amd64/net/http.a", entry{"__.PKGDEF", "http"})
	for _, input := range []string{"./pkg", "pkg/"} {
		require.NoError(t, extract.ExportInfo(input, "out", "exportconfig", "third_party/go"))
		config, err := os.ReadFile("exportconfig")
		require.NoError(t, err)
		assert.Equal(t, "packagefile net/http=third_party/go/out/linux_amd64/net/http.x\n", string(config))
	}
}

func TestExportInfoNoExportData(t *testing.T) {
	t.Chdir(t.TempDir())
	writeArchive(t, "pkg/linux_amd64/bad.a", entry{"_go_.o", "object"})
	err := extract.ExportInfo("pkg", "out", "exportconfig", "third_party/go")
	assert.ErrorContains(t, err, "no __.PKGDEF entry")
	assert.NoFileExists(t, "exportconfig")
}

// TestRealArchive tests against an archive written by the actual compiler (see the BUILD file).
func TestRealArchive(t *testing.T) {
	const archive = "tools/please_go/extract/test_archive.a"
	if os.Getenv("DATA") == "" {
		t.Skip("Compiled archive is only available when running under Please")
	}
	in := readArchive(t, archive)
	require.Greater(t, len(in), 1, "should contain object code as well as export data")

	tmp := t.TempDir()
	input := filepath.Join(tmp, "pkg")
	dest := filepath.Join(input, "linux_amd64/example.a")
	require.NoError(t, os.MkdirAll(filepath.Dir(dest), 0755))
	b, err := os.ReadFile(archive)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(dest, b, 0644))

	output := filepath.Join(tmp, "pkg_export")
	require.NoError(t, extract.ExportInfo(input, output, filepath.Join(tmp, "exportconfig"), "third_party/go"))
	out := readArchive(t, filepath.Join(output, "linux_amd64/example.x"))
	assert.Equal(t, in[:1], out)
	assert.True(t, strings.HasPrefix(out[0].Contents, "go object "), "should have kept the object header")
}

func writeArchive(t *testing.T, filename string, entries ...entry) {
	t.Helper()
	var buf bytes.Buffer
	w := ar.NewWriter(&buf)
	require.NoError(t, w.WriteGlobalHeader())
	for _, e := range entries {
		require.NoError(t, w.WriteHeader(&ar.Header{Name: e.Name, Size: int64(len(e.Contents)), Mode: 0644, ModTime: time.Unix(0, 0)}))
		_, err := io.WriteString(w, e.Contents)
		require.NoError(t, err)
	}
	require.NoError(t, os.MkdirAll(filepath.Dir(filename), 0755))
	require.NoError(t, os.WriteFile(filename, buf.Bytes(), 0644))
}

func readArchive(t *testing.T, filename string) []entry {
	t.Helper()
	f, err := os.Open(filename)
	require.NoError(t, err)
	defer f.Close()
	entries := []entry{}
	r := ar.NewReader(f)
	for {
		hdr, err := r.Next()
		if err == io.EOF {
			return entries
		}
		require.NoError(t, err)
		b, err := io.ReadAll(r)
		require.NoError(t, err)
		entries = append(entries, entry{hdr.Name, string(b)})
	}
}
