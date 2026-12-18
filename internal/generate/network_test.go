package generate

import (
	"context"
	"regexp"
	"testing"
	"time"
)

// networkRetryDelays are the waits before the integration tests repeat a
// step that failed to reach a download host. Together they outlast the
// outages of a few minutes seen on hosted CI runners.
var networkRetryDelays = []time.Duration{15 * time.Second, 45 * time.Second, 2 * time.Minute}

// networkFailure matches an output line that names a download host and a
// failure to reach it. It needs both, so that a failing test of a generated
// project, such as one that cannot reach its database, is never repeated.
var networkFailure = func() *regexp.Regexp {
	const (
		host = `(?:(?:proxy|sum)\.golang\.org|registry\.npmjs\.org|docker\.io|gcr\.io|github\.com|githubusercontent\.com)`
		fail = `(?:no such host|[Cc]ould not resolve host|no route to host|network is unreachable|i/o timeout|TLS handshake timeout|connection reset by peer|server misbehaving|Temporary failure in name resolution|EAI_AGAIN|ENOTFOUND|ETIMEDOUT|ECONNRESET)`
	)
	return regexp.MustCompile(`(?m)` + host + `.*` + fail + `|` + fail + `.*` + host)
}()

// retryNetwork runs step, which returns its output and error, and repeats it
// after each of delays while it fails to reach a download host. Any other
// failure is returned at once.
func retryNetwork(t *testing.T, delays []time.Duration, step func() (string, error)) (string, error) {
	t.Helper()
	for _, delay := range delays {
		out, err := step()
		if err == nil || !networkFailure.MatchString(out+"\n"+err.Error()) {
			return out, err
		}
		t.Logf("network failure, trying again in %s: %v\n%s", delay, err, out)
		time.Sleep(delay)
	}
	return step()
}

// generateOnline is Generate for integration tests, which download modules
// and npm packages. A failed Generate leaves nothing behind, so it can run
// again.
func generateOnline(t *testing.T, req Request) error {
	t.Helper()
	_, err := retryNetwork(t, networkRetryDelays, func() (string, error) {
		return "", Generate(context.Background(), req)
	})
	return err
}
