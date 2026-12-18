package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const repoRoot = "../../.."

// releaseFiles returns the files of a fake GitHub release.
func releaseFiles(t *testing.T, version string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	var sums strings.Builder
	for _, p := range platforms {
		binary := []byte("binary for " + p.goos + "/" + p.goarch)
		var data []byte
		if p.goos == "windows" {
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			f, err := w.Create(p.binary())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write(binary); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			data = buf.Bytes()
		} else {
			data = tarGz(t, p.binary(), binary)
		}
		name := p.archive(version)
		files[name] = data
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(data), name)
	}
	files["checksums.txt"] = []byte(sums.String())
	return files
}

// tarGz returns an archive with one file, without its executable bit: pack
// must set it.
func tarGz(t *testing.T, name string, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Size: int64(len(data)), Mode: 0o644}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// serveFiles serves files under /<tag>/.
func serveFiles(t *testing.T, tag string, files map[string][]byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[strings.TrimPrefix(r.URL.Path, "/"+tag+"/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func packTag(t *testing.T, tag string, files map[string][]byte) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "npm")
	err := run(t.Context(), []string{
		"pack", "-tag", tag, "-out", out, "-root", repoRoot, "-releases", serveFiles(t, tag, files),
	}, io.Discard)
	return out, err
}

func readPackage(t *testing.T, dir, name, version string) map[string]file {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, tarballName(name, version))) //nolint:gosec // G304: a file in the test's directory
	if err != nil {
		t.Fatal(err)
	}
	files, err := readTarball(data)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestPackTag(t *testing.T) {
	t.Parallel()

	out, err := packTag(t, "v1.2.3", releaseFiles(t, "1.2.3"))
	if err != nil {
		t.Fatalf("pack error = %v", err)
	}
	for _, p := range platforms {
		files := readPackage(t, out, p.packageName(), "1.2.3")
		binary := files["package/bin/"+p.binary()]
		if want := "binary for " + p.goos + "/" + p.goarch; string(binary.data) != want {
			t.Errorf("%s: binary = %q, want %q", p.packageName(), binary.data, want)
		}
		if binary.mode != 0o755 {
			t.Errorf("%s: binary mode = %o, want 755", p.packageName(), binary.mode)
		}
		var pkg map[string]any
		if err := json.Unmarshal(files["package/package.json"].data, &pkg); err != nil {
			t.Fatal(err)
		}
		if pkg["name"] != p.packageName() || pkg["version"] != "1.2.3" ||
			fmt.Sprint(pkg["os"], pkg["cpu"]) != fmt.Sprintf("[%s] [%s]", p.node, p.cpu) {
			t.Errorf("%s: package.json = %v", p.packageName(), pkg)
		}
		if pkg["bin"] != nil || pkg["scripts"] != nil {
			t.Errorf("%s: package.json has bin or scripts", p.packageName())
		}
	}

	files := readPackage(t, out, launcher, "1.2.3")
	var pkg struct {
		Version              string
		Scripts              map[string]string
		Dependencies         map[string]string
		OptionalDependencies map[string]string
	}
	if err := json.Unmarshal(files["package/package.json"].data, &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.Version != "1.2.3" || pkg.Scripts != nil || pkg.Dependencies != nil || len(pkg.OptionalDependencies) != len(platforms) {
		t.Errorf("launcher package.json = %+v", pkg)
	}
	for name, version := range pkg.OptionalDependencies {
		if version != "1.2.3" {
			t.Errorf("launcher depends on %s@%s, want exactly 1.2.3", name, version)
		}
	}
	if mode := files["package/bin/gobento.js"].mode; mode != 0o755 {
		t.Errorf("launcher mode = %o, want 755", mode)
	}
}

// TestPackDist covers the GoReleaser output directory that CI uses, and that
// tarballs of another version do not stay behind.
func TestPackDist(t *testing.T) {
	t.Parallel()

	dist, out := t.TempDir(), t.TempDir()
	files := releaseFiles(t, "0.3.1-ci")
	files["metadata.json"] = []byte(`{"project_name":"gobento","version":"0.3.1-ci"}`)
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dist, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(out, "gobento-0.0.1.tgz"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"pack", "-dist", dist, "-out", out, "-root", repoRoot}, io.Discard); err != nil {
		t.Fatalf("pack error = %v", err)
	}
	got, _ := filepath.Glob(filepath.Join(out, "*.tgz"))
	if len(got) != len(packageNames()) {
		t.Errorf("out holds %v, want %d tarballs of one version", got, len(packageNames()))
	}
}

func TestPackRejects(t *testing.T) {
	t.Parallel()

	linux := platforms[3].archive("1.2.3")
	for name, tt := range map[string]struct {
		tag    string
		change func(map[string][]byte)
		want   string
	}{
		"wrong checksum":   {"v1.2.3", func(f map[string][]byte) { f[linux] = f[platforms[2].archive("1.2.3")] }, "does not match"},
		"missing archive":  {"v1.2.3", func(f map[string][]byte) { delete(f, linux) }, "has no file"},
		"missing checksum": {"v1.2.3", func(f map[string][]byte) { f["checksums.txt"] = nil }, "does not list"},
		"no v":             {"1.2.3", nil, "not a release tag"},
		"not semver":       {"v1.2", nil, "not a release tag"},
		"path in tag":      {"v1.2.3/../x", nil, "not a release tag"},
		"build metadata":   {"v1.2.3+x", nil, "not a release tag"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := releaseFiles(t, "1.2.3")
			if tt.change != nil {
				tt.change(files)
			}
			out, err := packTag(t, tt.tag, files)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("pack error = %v, want one with %q", err, tt.want)
			}
			if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("a failed pack wrote %s (%v)", out, err)
			}
		})
	}
}

func TestRunRejectsArguments(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{nil, {"other"}, {"pack"}, {"pack", "-tag", "v1.2.3", "-dist", "x"}, {"publish", "x"}} {
		if err := run(t.Context(), args, io.Discard); err == nil {
			t.Errorf("run(%v) error = nil, want an error", args)
		}
	}
}

// fakeRegistry is an npm registry that a fake npm command publishes to.
type fakeRegistry struct {
	url       string
	tarballs  map[string][]byte // by "<name>/<version>"
	order     []string
	distTags  []string
	failAfter int // fail every publish once this many succeeded
}

func newFakeRegistry(t *testing.T) *fakeRegistry {
	t.Helper()
	reg := &fakeRegistry{tarballs: make(map[string][]byte), failAfter: 100}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, isTarball := strings.CutPrefix(r.URL.Path, "/tarball/")
		data, ok := reg.tarballs[strings.TrimPrefix(key, "/")]
		switch {
		case !ok:
			http.NotFound(w, r)
		case isTarball:
			_, _ = w.Write(data)
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"dist": map[string]string{"tarball": reg.url + "/tarball" + r.URL.Path},
			})
		}
	}))
	t.Cleanup(srv.Close)
	reg.url = srv.URL
	return reg
}

func (r *fakeRegistry) npm(_ context.Context, args ...string) error {
	if len(r.order) >= r.failAfter {
		return errors.New("registry is down")
	}
	if args[0] != "publish" || !slices.Contains(args, "--provenance=true") || !slices.Contains(args, "public") {
		return fmt.Errorf("unexpected npm arguments %v", args)
	}
	data, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	files, err := readTarball(data)
	if err != nil {
		return err
	}
	var pkg struct{ Name, Version string }
	if err := json.Unmarshal(files["package/package.json"].data, &pkg); err != nil {
		return err
	}
	r.tarballs[pkg.Name+"/"+pkg.Version] = data
	r.order = append(r.order, pkg.Name)
	r.distTags = append(r.distTags, args[slices.Index(args, "--tag")+1])
	return nil
}

func (r *fakeRegistry) publish(t *testing.T, dir, tag string) error {
	t.Helper()
	return publisher{
		dir: dir, registry: r.url, tag: tag, provenance: true, npm: r.npm, poll: time.Millisecond, wait: 50 * time.Millisecond,
	}.run(t.Context(), io.Discard)
}

func TestPublishOrderAndRetry(t *testing.T) {
	t.Parallel()

	dir, err := packTag(t, "v1.2.3", releaseFiles(t, "1.2.3"))
	if err != nil {
		t.Fatal(err)
	}
	reg := newFakeRegistry(t)
	reg.failAfter = 3
	if err := reg.publish(t, dir, "v1.2.3"); err == nil {
		t.Fatal("publish error = nil, want the registry's error")
	}
	reg.failAfter = 100
	if err := reg.publish(t, dir, "v1.2.3"); err != nil {
		t.Fatalf("second publish error = %v", err)
	}
	if !slices.Equal(reg.order, packageNames()) {
		t.Errorf("published %v, want each package once, in the order %v", reg.order, packageNames())
	}
	if reg.order[len(reg.order)-1] != launcher || reg.distTags[0] != "latest" {
		t.Errorf("last package = %s, dist-tag = %s", reg.order[len(reg.order)-1], reg.distTags[0])
	}
	if err := reg.publish(t, dir, "v1.2.3"); err != nil || len(reg.order) != len(packageNames()) {
		t.Errorf("third publish: error = %v, %d publishes", err, len(reg.order))
	}
}

func TestPublishPrerelease(t *testing.T) {
	t.Parallel()

	dir, err := packTag(t, "v1.2.3-rc.1", releaseFiles(t, "1.2.3-rc.1"))
	if err != nil {
		t.Fatal(err)
	}
	reg := newFakeRegistry(t)
	if err := reg.publish(t, dir, ""); err != nil {
		t.Fatal(err)
	}
	if got := slices.Compact(reg.distTags); !slices.Equal(got, []string{"next"}) {
		t.Errorf("dist-tags = %v, want only next", got)
	}
}

func TestPublishRejects(t *testing.T) {
	t.Parallel()

	dir, err := packTag(t, "v1.2.3", releaseFiles(t, "1.2.3"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("different files", func(t *testing.T) {
		t.Parallel()
		reg := newFakeRegistry(t)
		other, err := writeTarball(map[string]file{"package.json": {[]byte("{}"), 0o644}})
		if err != nil {
			t.Fatal(err)
		}
		reg.tarballs[launcher+"/1.2.3"] = other
		if err := reg.publish(t, dir, ""); err == nil || !strings.Contains(err.Error(), "different files") {
			t.Errorf("publish error = %v, want one about different files", err)
		}
		if len(reg.order) != 0 {
			t.Errorf("published %v before the conflict was found", reg.order)
		}
	})

	t.Run("other tag", func(t *testing.T) {
		t.Parallel()
		reg := newFakeRegistry(t)
		if err := reg.publish(t, dir, "v1.2.4"); err == nil || len(reg.order) != 0 {
			t.Errorf("publish error = %v, published %v", err, reg.order)
		}
	})

	t.Run("platform package never appears", func(t *testing.T) {
		t.Parallel()
		reg := newFakeRegistry(t)
		npm := func(ctx context.Context, args ...string) error {
			err := reg.npm(ctx, args...)
			delete(reg.tarballs, platforms[0].packageName()+"/1.2.3")
			return err
		}
		err := publisher{dir: dir, registry: reg.url, provenance: true, npm: npm, poll: time.Millisecond, wait: 50 * time.Millisecond}.run(t.Context(), io.Discard)
		if !errors.Is(err, context.DeadlineExceeded) || slices.Contains(reg.order, launcher) {
			t.Errorf("publish error = %v, published %v; want a timeout before the launcher", err, reg.order)
		}
	})
}

// TestPublishMissingTarball does not share a directory with other tests,
// because it removes a file.
func TestPublishMissingTarball(t *testing.T) {
	t.Parallel()
	dir, err := packTag(t, "v1.2.3", releaseFiles(t, "1.2.3"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, tarballName(platforms[0].packageName(), "1.2.3"))); err != nil {
		t.Fatal(err)
	}
	reg := newFakeRegistry(t)
	if err := reg.publish(t, dir, ""); err == nil || len(reg.order) != 0 {
		t.Errorf("publish error = %v, published %v", err, reg.order)
	}
}
