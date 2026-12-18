package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	releasesURL = "https://github.com/Tales-of-zuna/gobento/releases/download"
	launcher    = "gobento"
	scope       = "@zunadev/"
	// placeholder is the version in npm/gobento/package.json, replaced by
	// the version being packed.
	placeholder = `"0.0.0"`
)

// platform is one GoReleaser target and its name in Node.js.
type platform struct {
	goos, goarch string
	// node and cpu are process.platform and process.arch.
	node, cpu string
}

var platforms = []platform{
	{"darwin", "arm64", "darwin", "arm64"},
	{"darwin", "amd64", "darwin", "x64"},
	{"linux", "arm64", "linux", "arm64"},
	{"linux", "amd64", "linux", "x64"},
	{"windows", "arm64", "win32", "arm64"},
	{"windows", "amd64", "win32", "x64"},
}

func (p platform) packageName() string { return scope + "gobento-" + p.node + "-" + p.cpu }

func (p platform) binary() string {
	if p.goos == "windows" {
		return "gobento.exe"
	}
	return "gobento"
}

func (p platform) archive(version string) string {
	ext := ".tar.gz"
	if p.goos == "windows" {
		ext = ".zip"
	}
	return "gobento_" + version + "_" + p.goos + "_" + p.goarch + ext
}

// packageNames returns every package in publish order: the launcher comes
// last, when the packages it depends on exist.
func packageNames() []string {
	names := make([]string, 0, len(platforms)+1)
	for _, p := range platforms {
		names = append(names, p.packageName())
	}
	return append(names, launcher)
}

// tarballName is the file name `npm pack` gives a package.
func tarballName(name, version string) string {
	return strings.ReplaceAll(strings.TrimPrefix(name, "@"), "/", "-") + "-" + version + ".tgz"
}

// semver matches a version without build metadata, which npm drops.
var semver = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-(0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9]\d*|\d*[A-Za-z-][0-9A-Za-z-]*))*)?$`)

func versionOfTag(tag string) (string, error) {
	version, ok := strings.CutPrefix(tag, "v")
	if !ok || !semver.MatchString(version) {
		return "", fmt.Errorf("%q is not a release tag such as v1.2.3", tag)
	}
	return version, nil
}

// packer writes the npm tarballs of one version.
type packer struct {
	tag, dist           string
	out, root, releases string
}

func (p packer) run(ctx context.Context, stdout io.Writer) error {
	if (p.tag == "") == (p.dist == "") {
		return errors.New("pass either -tag or -dist")
	}
	version, err := p.version()
	if err != nil {
		return err
	}

	sums, err := p.read(ctx, "checksums.txt")
	if err != nil {
		return err
	}
	checksums := parseChecksums(sums)
	license, err := os.ReadFile(filepath.Join(p.root, "LICENSE"))
	if err != nil {
		return err
	}

	// Build everything before writing, so a failure leaves no partial set.
	tarballs := make(map[string][]byte)
	for _, pl := range platforms {
		name := pl.archive(version)
		archive, err := p.read(ctx, name)
		if err != nil {
			return err
		}
		want, ok := checksums[name]
		if !ok {
			return fmt.Errorf("checksums.txt does not list %s", name)
		}
		if sum := sha256.Sum256(archive); hex.EncodeToString(sum[:]) != want {
			return fmt.Errorf("%s does not match its SHA-256 in checksums.txt", name)
		}
		binary, err := extract(archive, pl)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		files, err := platformFiles(pl, version, binary, license)
		if err != nil {
			return err
		}
		if tarballs[pl.packageName()], err = writeTarball(files); err != nil {
			return err
		}
	}
	files, err := launcherFiles(filepath.Join(p.root, "npm", "gobento"), version, license)
	if err != nil {
		return err
	}
	if tarballs[launcher], err = writeTarball(files); err != nil {
		return err
	}

	if err := os.MkdirAll(p.out, 0o750); err != nil {
		return err
	}
	// publish takes every tarball in the directory, so it must hold one version.
	stale, err := filepath.Glob(filepath.Join(p.out, "*.tgz"))
	if err != nil {
		return err
	}
	for _, name := range stale {
		if err := os.Remove(name); err != nil {
			return err
		}
	}
	for _, name := range packageNames() {
		file := filepath.Join(p.out, tarballName(name, version))
		if err := os.WriteFile(file, tarballs[name], 0o600); err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdout, file)
	}
	return nil
}

// version returns the version of the tag, or the one GoReleaser recorded.
func (p packer) version() (string, error) {
	if p.tag != "" {
		return versionOfTag(p.tag)
	}
	data, err := os.ReadFile(filepath.Join(p.dist, "metadata.json"))
	if err != nil {
		return "", err
	}
	var metadata struct{ Version string }
	if err := json.Unmarshal(data, &metadata); err != nil {
		return "", fmt.Errorf("metadata.json: %w", err)
	}
	return versionOfTag("v" + metadata.Version)
}

// read returns a file of the release.
func (p packer) read(ctx context.Context, name string) ([]byte, error) {
	if p.dist != "" {
		return os.ReadFile(filepath.Join(p.dist, name)) //nolint:gosec // G304: a GoReleaser output file
	}
	body, found, err := get(ctx, p.releases+"/"+p.tag+"/"+name)
	if err == nil && !found {
		err = fmt.Errorf("release %s has no file %s", p.tag, name)
	}
	return body, err
}

// parseChecksums reads "<sha256>  <file name>" lines.
func parseChecksums(data []byte) map[string]string {
	sums := make(map[string]string)
	for line := range strings.Lines(string(data)) {
		if fields := strings.Fields(line); len(fields) == 2 {
			sums[fields[1]] = strings.ToLower(fields[0])
		}
	}
	return sums
}

// extract returns the binary in a release archive.
func extract(archive []byte, p platform) ([]byte, error) {
	if p.goos != "windows" {
		files, err := readTarball(archive)
		if err != nil {
			return nil, err
		}
		if f, ok := files[p.binary()]; ok && len(f.data) > 0 {
			return f.data, nil
		}
		return nil, fmt.Errorf("no file %s", p.binary())
	}
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, err
	}
	f, err := r.Open(p.binary())
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // only read
	data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err == nil && (len(data) == 0 || len(data) > maxFile) {
		err = fmt.Errorf("%s has an unexpected size", p.binary())
	}
	return data, err
}

// manifest is the package.json of a platform package. It has no "bin", so
// only the launcher provides the gobento command.
type manifest struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	Homepage    string            `json:"homepage"`
	Repository  map[string]string `json:"repository"`
	License     string            `json:"license"`
	OS          []string          `json:"os"`
	CPU         []string          `json:"cpu"`
}

func platformFiles(p platform, version string, binary, license []byte) (map[string]file, error) {
	pkg, err := json.MarshalIndent(manifest{
		Name:        p.packageName(),
		Version:     version,
		Description: "The " + p.node + "-" + p.cpu + " binary of gobento",
		Homepage:    "https://tales-of-zuna.github.io/gobento/",
		// Provenance needs the repository it is published from.
		Repository: map[string]string{"type": "git", "url": "git+https://github.com/Tales-of-zuna/gobento.git"},
		License:    "MIT",
		OS:         []string{p.node},
		CPU:        []string{p.cpu},
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	readme := "# " + p.packageName() + "\n\n" +
		"The " + p.node + "-" + p.cpu + " binary of [gobento](https://www.npmjs.com/package/gobento).\n" +
		"Install `gobento` instead, which depends on this package.\n"
	return map[string]file{
		"package.json": {append(pkg, '\n'), 0o644},
		"README.md":    {[]byte(readme), 0o644},
		"LICENSE":      {license, 0o644},
		// npm makes only the files named in "bin" executable.
		"bin/" + p.binary(): {binary, 0o755},
	}, nil
}

// launcherFiles reads the launcher from dir and sets its version.
func launcherFiles(dir, version string, license []byte) (map[string]file, error) {
	files := map[string]file{"LICENSE": {license, 0o644}}
	for name, mode := range map[string]int64{
		"package.json": 0o644, "README.md": 0o644, "bin/gobento.js": 0o755, "lib/launcher.js": 0o644,
	} {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name))) //nolint:gosec // G304: a file of this repository
		if err != nil {
			return nil, err
		}
		files[name] = file{data, mode}
	}

	pkg := string(files["package.json"].data)
	// The package's own version, and one dependency per platform.
	if got, want := strings.Count(pkg, placeholder), len(platforms)+1; got != want {
		return nil, fmt.Errorf("npm/gobento/package.json has the version %s %d times, want %d", placeholder, got, want)
	}
	for _, p := range platforms {
		if !strings.Contains(pkg, `"`+p.packageName()+`": `+placeholder) {
			return nil, fmt.Errorf("npm/gobento/package.json does not depend on %s", p.packageName())
		}
	}
	files["package.json"] = file{[]byte(strings.ReplaceAll(pkg, placeholder, `"`+version+`"`)), 0o644}
	return files, nil
}
