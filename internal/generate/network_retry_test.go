package generate

import (
	"errors"
	"testing"
	"time"
)

func TestRetryNetwork(t *testing.T) {
	const (
		dns     = `go: github.com/dustin/go-humanize@v1.1.0: Get "https://proxy.golang.org/github.com/dustin/go-humanize/@v/v1.1.0.mod": dial tcp: lookup proxy.golang.org on 168.63.129.16:53: read udp 172.17.0.3:47763->168.63.129.16:53: i/o timeout`
		noRoute = `go: gorm.io/gorm@v1.31.2: Get "https://proxy.golang.org/gorm.io/gorm/@v/v1.31.2.info": dial tcp 142.251.46.81:443: connect: no route to host`
		git     = `fatal: unable to access 'https://github.com/x/y/': Could not resolve host: github.com`
		npm     = `npm error network request to https://registry.npmjs.org/vite failed, reason: getaddrinfo EAI_AGAIN registry.npmjs.org`
	)
	tests := []struct {
		name     string
		failures []string // the output of each failing attempt; the next one passes
		want     int      // attempts
		wantErr  bool
	}{
		{name: "passes", want: 1},
		{name: "recovers", failures: []string{dns, noRoute}, want: 3},
		{name: "git host", failures: []string{git}, want: 2},
		{name: "npm registry", failures: []string{npm}, want: 2},
		{name: "outage outlasts the retries", failures: []string{dns, dns, dns}, want: 3, wantErr: true},
		{name: "test failure", failures: []string{"--- FAIL: TestOpen"}, want: 1, wantErr: true},
		{name: "database out of reach", failures: []string{"dial tcp 127.0.0.1:5432: i/o timeout"}, want: 1, wantErr: true},
		{name: "unknown version", failures: []string{"go: reading https://proxy.golang.org/x/@v/v9.info: 404 Not Found"}, want: 1, wantErr: true},
		{name: "host and failure on different lines", failures: []string{"get https://proxy.golang.org/x\nread db: i/o timeout"}, want: 1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := 0
			_, err := retryNetwork(t, []time.Duration{0, 0}, func() (string, error) {
				got++
				if got <= len(tt.failures) {
					return tt.failures[got-1], errors.New("exit status 1")
				}
				return "", nil
			})
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("retryNetwork() ran the step %d times with error %v, want %d times, error %t", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
