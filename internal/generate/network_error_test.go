package generate

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateNetworkFailures covers spec "Network failures name the cause":
// the cause and the setting to check come first, then the command and its
// output.
func TestGenerateNetworkFailures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     func(t *testing.T, target string) Request
		command error
		setting string
		output  string
	}{
		{
			name:    "go",
			req:     func(t *testing.T, target string) Request { return testRequest(t, target, "FAKE_GO_GET=fail") },
			command: ErrGoCommand, setting: "GOPROXY", output: "no such host",
		},
		{
			name:    "npm",
			req:     func(t *testing.T, target string) Request { return scaffoldRequest(t, target, "FAKE_NPM=fail") },
			command: ErrNPMCommand, setting: "npm config get registry", output: "npm error code ENOTFOUND",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := Generate(context.Background(), tt.req(t, filepath.Join(t.TempDir(), "shop")))
			if !errors.Is(err, ErrNetwork) || !errors.Is(err, tt.command) {
				t.Fatalf("Generate() error = %v, want ErrNetwork and %v", err, tt.command)
			}
			first, rest, _ := strings.Cut(err.Error(), "\n")
			if !strings.HasPrefix(first, ErrNetwork.Error()) || !strings.Contains(first, tt.setting) {
				t.Errorf("first line = %q, want the network cause and %q", first, tt.setting)
			}
			if !strings.Contains(rest, tt.command.Error()) || !strings.Contains(rest, tt.output) {
				t.Errorf("details = %q, want the failed command and %q", rest, tt.output)
			}
		})
	}
}

func TestExplainNetwork(t *testing.T) {
	t.Parallel()

	plain := errors.New("write go.mod: i/o timeout")
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"go: no such host", fmt.Errorf("%w: go get\ndial tcp: lookup proxy.golang.org: no such host", ErrGoCommand), true},
		{"go: refused", fmt.Errorf("%w: go get\ndial tcp 127.0.0.1:9: connect: connection refused", ErrGoCommand), true},
		{"go: TLS timeout", fmt.Errorf("%w: go get\nnet/http: TLS handshake timeout", ErrGoCommand), true},
		{"go: git", fmt.Errorf("%w: go get\nfatal: unable to access: Could not resolve host: github.com", ErrGoCommand), true},
		{"go: unknown version", fmt.Errorf("%w: go get\nexample.com/lib@v9.9.9: 404 Not Found", ErrGoCommand), false},
		{"npm: refused", fmt.Errorf("%w: npm create\nnpm error code ECONNREFUSED", ErrNPMCommand), true},
		{"npm: old prefix", fmt.Errorf("%w: npm create\nnpm ERR! code EAI_AGAIN", ErrNPMCommand), true},
		{"npm: not found", fmt.Errorf("%w: npm create\nnpm error code E404", ErrNPMCommand), false},
		{"another error", plain, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := explainNetwork(tt.err)
			if errors.Is(got, ErrNetwork) != tt.want {
				t.Errorf("explainNetwork() = %v, network = %t, want %t", got, !tt.want, tt.want)
			}
			if !tt.want && got != tt.err { //nolint:errorlint // other errors must be returned unchanged
				t.Errorf("explainNetwork() = %v, want the error unchanged", got)
			}
		})
	}
}
