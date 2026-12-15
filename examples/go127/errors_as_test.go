package modern

import (
	"errors"
	"fmt"
	"net"
	"testing"
)

func TestNetworkErrorExtractionDistinguishesTypedNil(t *testing.T) {
	var typedNil *net.OpError
	realError := &net.OpError{Op: "read", Err: errors.New("offline test")}
	for _, tc := range []struct {
		name  string
		err   error
		match bool
		op    string
	}{
		{"nil interface", nil, false, ""},
		{"other type", errors.New("plain"), false, ""},
		{"typed nil pointer", typedNil, true, ""},
		{"wrapped network error", fmt.Errorf("client: %w", realError), true, "read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var netErr *net.OpError
			matched := errors.As(tc.err, &netErr)
			modernErr, ok := errors.AsType[*net.OpError](tc.err)
			if matched != tc.match || ok != tc.match || modernErr != netErr {
				t.Fatalf("matched=%v; AsType ok=%v; pointers differ=%v", matched, ok, modernErr != netErr)
			}
			var classicOp, modernOp string
			if matched && netErr != nil {
				classicOp = netErr.Op
			}
			if ok && modernErr != nil {
				modernOp = modernErr.Op
			}
			if classicOp != tc.op || modernOp != tc.op {
				t.Fatalf("classic %q; modern %q; want %q", classicOp, modernOp, tc.op)
			}
		})
	}
}
