// Command npmrelease builds and publishes gobento's npm packages: the
// launcher in npm/gobento, and one package per platform with the binary of a
// GitHub release. The design is in openspec/changes/npm-distribution.
//
// Usage, from the repository root:
//
//	go run ./internal/tools/npmrelease pack -tag v0.2.0 -out dist/npm  # from a GitHub release
//	go run ./internal/tools/npmrelease pack -dist dist -out dist/npm   # from a GoReleaser snapshot
//	go run ./internal/tools/npmrelease publish -dir dist/npm           # in npm-publish.yml
//
// publish runs `npm publish`, which takes its credentials from npm itself
// (trusted publishing in CI). This program never handles any.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "npmrelease:", err)
		os.Exit(1)
	}
}

// client is used for every download; release archives are a few megabytes.
var client = &http.Client{Timeout: 5 * time.Minute}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("name a command: pack or publish")
	}
	fl := flag.NewFlagSet("npmrelease "+args[0], flag.ContinueOnError)
	switch args[0] {
	case "pack":
		var p packer
		fl.StringVar(&p.tag, "tag", "", "pack the archives of this GitHub release, for example v0.2.0")
		fl.StringVar(&p.dist, "dist", "", "pack the archives in this GoReleaser output directory instead")
		fl.StringVar(&p.out, "out", "dist/npm", "write the tarballs to this directory")
		fl.StringVar(&p.root, "root", ".", "the root of the gobento repository")
		fl.StringVar(&p.releases, "releases", releasesURL, "the base URL of release downloads")
		if err := parse(fl, args[1:]); err != nil {
			return err
		}
		return p.run(ctx, stdout)
	case "publish":
		p := publisher{npm: runNPM, poll: 5 * time.Second, wait: 5 * time.Minute}
		fl.StringVar(&p.dir, "dir", "dist/npm", "the directory with the tarballs written by pack")
		fl.StringVar(&p.registry, "registry", registryURL, "the npm registry")
		fl.StringVar(&p.tag, "tag", "", "fail unless the tarballs have the version of this git tag")
		fl.BoolVar(&p.provenance, "provenance", true, "publish with provenance, which npm only supports in CI")
		if err := parse(fl, args[1:]); err != nil {
			return err
		}
		return p.run(ctx, stdout)
	default:
		return fmt.Errorf("unknown command %q: use pack or publish", args[0])
	}
}

func parse(fl *flag.FlagSet, args []string) error {
	if err := fl.Parse(args); err != nil {
		return err
	}
	if fl.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", fl.Args())
	}
	return nil
}

// get downloads url. found is false when the server answers 404.
func get(ctx context.Context, url string) (body []byte, found bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close() //nolint:errcheck // only read
	switch resp.StatusCode {
	case http.StatusOK:
		body, err = io.ReadAll(io.LimitReader(resp.Body, maxFile+1))
		if err == nil && len(body) > maxFile {
			err = fmt.Errorf("%s is larger than %d bytes", url, maxFile)
		}
		return body, true, err
	case http.StatusNotFound:
		return nil, false, nil
	default:
		return nil, false, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
}
