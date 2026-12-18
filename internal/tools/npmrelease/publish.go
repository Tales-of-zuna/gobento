package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const registryURL = "https://registry.npmjs.org"

// publisher publishes the tarballs of one version. Running it again finishes
// a publish that stopped halfway.
type publisher struct {
	dir, registry, tag string
	provenance         bool
	// npm runs the npm command with the given arguments.
	npm func(ctx context.Context, args ...string) error
	// poll and wait bound the wait for the registry to serve a package.
	poll, wait time.Duration
}

func (p publisher) run(ctx context.Context, stdout io.Writer) error {
	version, tarballs, err := p.tarballs()
	if err != nil {
		return err
	}
	distTag := "latest"
	if strings.Contains(version, "-") {
		distTag = "next"
	}

	// Compare everything that exists first, so a conflict publishes nothing.
	exists := make(map[string]bool)
	for _, name := range packageNames() {
		if exists[name], err = p.published(ctx, name, version, tarballs[name].data); err != nil {
			return err
		}
	}
	for _, name := range packageNames() {
		if name == launcher {
			if err := p.waitForPlatforms(ctx, version); err != nil {
				return err
			}
		}
		if exists[name] {
			_, _ = fmt.Fprintf(stdout, "%s@%s is already published\n", name, version)
			continue
		}
		if err := p.npm(ctx, "publish", tarballs[name].path,
			"--access", "public", "--tag", distTag, "--registry", p.registry,
			fmt.Sprintf("--provenance=%t", p.provenance)); err != nil {
			return fmt.Errorf("publish %s@%s: %w", name, version, err)
		}
		_, _ = fmt.Fprintf(stdout, "published %s@%s\n", name, version)
	}
	return nil
}

type tarball struct {
	path string
	data []byte
}

// tarballs reads the directory, which must hold every package at one version.
func (p publisher) tarballs() (version string, byName map[string]tarball, err error) {
	paths, err := filepath.Glob(filepath.Join(p.dir, "*.tgz"))
	if err != nil {
		return "", nil, err
	}
	byName = make(map[string]tarball)
	for _, path := range paths {
		data, err := os.ReadFile(path) //nolint:gosec // G304: a tarball written by pack
		if err != nil {
			return "", nil, err
		}
		files, err := readTarball(data)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", path, err)
		}
		var pkg struct{ Name, Version string }
		if err := json.Unmarshal(files["package/package.json"].data, &pkg); err != nil {
			return "", nil, fmt.Errorf("%s: package.json: %w", path, err)
		}
		if version == "" {
			version = pkg.Version
		}
		if pkg.Version != version {
			return "", nil, fmt.Errorf("%s holds the versions %s and %s", p.dir, version, pkg.Version)
		}
		// npm reads a bare "a/b.tgz" as a GitHub repository.
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", nil, err
		}
		byName[pkg.Name] = tarball{abs, data}
	}
	for _, name := range packageNames() {
		if _, ok := byName[name]; !ok {
			return "", nil, fmt.Errorf("%s has no tarball of %s", p.dir, name)
		}
	}
	if len(byName) != len(packageNames()) || len(paths) != len(byName) {
		return "", nil, fmt.Errorf("%s has %d tarballs, want %d", p.dir, len(paths), len(packageNames()))
	}
	if p.tag != "" {
		want, err := versionOfTag(p.tag)
		if err != nil {
			return "", nil, err
		}
		if version != want {
			return "", nil, fmt.Errorf("the tarballs have version %s, but the tag is %s", version, p.tag)
		}
	}
	return version, byName, nil
}

// published reports whether the registry has the version, and fails if it
// has other files than data.
func (p publisher) published(ctx context.Context, name, version string, data []byte) (bool, error) {
	url, err := p.tarballURL(ctx, name, version)
	if err != nil || url == "" {
		return false, err
	}
	existing, found, err := get(ctx, url)
	if err == nil && !found {
		err = errors.New("the registry lists the version but not its tarball")
	}
	if err != nil {
		return false, fmt.Errorf("%s@%s: %w", name, version, err)
	}
	same, err := sameFiles(existing, data)
	if err == nil && !same {
		err = errors.New("already published with different files; npm never replaces a version, so release a new one")
	}
	if err != nil {
		return false, fmt.Errorf("%s@%s: %w", name, version, err)
	}
	return true, nil
}

// tarballURL returns where the registry serves the version, or "" when it
// does not have it.
func (p publisher) tarballURL(ctx context.Context, name, version string) (string, error) {
	body, found, err := get(ctx, p.registry+"/"+strings.ReplaceAll(name, "/", "%2f")+"/"+version)
	if err != nil || !found {
		return "", err
	}
	var pkg struct{ Dist struct{ Tarball string } }
	if err := json.Unmarshal(body, &pkg); err != nil {
		return "", fmt.Errorf("%s@%s: %w", name, version, err)
	}
	if pkg.Dist.Tarball == "" {
		return "", fmt.Errorf("%s@%s: the registry names no tarball", name, version)
	}
	return pkg.Dist.Tarball, nil
}

// waitForPlatforms waits until the registry serves every platform package,
// so that nobody can install a launcher without its binary.
func (p publisher) waitForPlatforms(ctx context.Context, version string) error {
	ctx, cancel := context.WithTimeout(ctx, p.wait)
	defer cancel()
	for _, pl := range platforms {
		for {
			url, err := p.tarballURL(ctx, pl.packageName(), version)
			if url != "" {
				break
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("the registry does not serve %s@%s yet; run the publish again later: %w",
					pl.packageName(), version, errors.Join(ctx.Err(), err))
			case <-time.After(p.poll):
			}
		}
	}
	return nil
}

// runNPM runs npm with the terminal and environment of this process.
func runNPM(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "npm", args...) //nolint:gosec // G204: fixed arguments and paths of our own tarballs
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
