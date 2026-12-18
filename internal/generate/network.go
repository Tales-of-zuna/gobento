package generate

import (
	"errors"
	"fmt"
	"regexp"
)

// ErrNetwork reports that the go command or npm failed because of the
// network. The error also wraps ErrGoCommand or ErrNPMCommand.
var ErrNetwork = errors.New("network problem")

// goNetworkPattern matches the messages of Go's network stack, and of git for
// modules fetched without a proxy, in the output of a failed go command.
var goNetworkPattern = regexp.MustCompile(`dial tcp|no such host|connection refused|connection reset|i/o timeout|TLS handshake timeout|network is unreachable|no route to host|Could not resolve host`)

// npmNetworkPattern matches npm's error code line for a network failure.
var npmNetworkPattern = regexp.MustCompile(`\bcode (ECONNREFUSED|ECONNRESET|EAI_AGAIN|EHOSTUNREACH|ENETUNREACH|ENOTFOUND|ETIMEDOUT|ERR_SOCKET_TIMEOUT)\b`)

// explainNetwork puts the cause and what to do about it on a line before err
// when err is a go or npm failure caused by the network. It returns every
// other error unchanged.
func explainNetwork(err error) error {
	switch {
	case errors.Is(err, ErrGoCommand) && goNetworkPattern.MatchString(err.Error()):
		return fmt.Errorf("%w: go could not download over the network; check your connection and the GOPROXY setting (go env GOPROXY), then run gobento again\n%w", ErrNetwork, err)
	case errors.Is(err, ErrNPMCommand) && npmNetworkPattern.MatchString(err.Error()):
		return fmt.Errorf("%w: npm could not download over the network; check your connection and npm's registry setting (npm config get registry), then run gobento again\n%w", ErrNetwork, err)
	}
	return err
}
