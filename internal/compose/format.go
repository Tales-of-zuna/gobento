package compose

import (
	"go/format"
	"sync"
)

// formattedGo maps rendered Go code to its gofmt form. Supported composes
// every candidate selection, and most of them share most of their files, so
// formatting each distinct file once saves most of that work. The catalog
// is fixed for the life of the process, which bounds the size.
var formattedGo sync.Map // string -> string

// formatGo returns src as gofmt formats it. The caller owns the result.
func formatGo(src []byte) ([]byte, error) {
	key := string(src)
	if out, ok := formattedGo.Load(key); ok {
		return []byte(out.(string)), nil //nolint:forcetypeassert // only strings are stored
	}
	out, err := format.Source(src)
	if err != nil {
		return nil, err
	}
	formattedGo.Store(key, string(out))
	return out, nil
}
