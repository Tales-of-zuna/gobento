package compose

import (
	"testing"
)

// TestFormatGo checks that remembered results equal fresh ones, that a
// caller cannot change them, and that errors are reported every time.
func TestFormatGo(t *testing.T) {
	t.Parallel()

	const src, want = "package p\nfunc  f( ) { }\n", "package p\n\nfunc f() {}\n"
	for i := range 3 {
		got, err := formatGo([]byte(src))
		if err != nil || string(got) != want {
			t.Fatalf("call %d: formatGo() = %q, %v, want %q", i, got, err, want)
		}
		for j := range got {
			got[j] = 'x'
		}
	}
	for i := range 2 {
		if got, err := formatGo([]byte("package p\nfunc {")); err == nil {
			t.Errorf("call %d: formatGo() of invalid code = %q, want an error", i, got)
		}
	}
}
