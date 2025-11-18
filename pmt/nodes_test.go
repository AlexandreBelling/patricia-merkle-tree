package pmt

import (
	"fmt"
	"testing"
)

func TestCompactPath(t *testing.T) {

	res := []struct {
		compact     []byte
		expectedHex string
	}{
		{
			compact:     compactPath(Path{0x1, 0x2, 0x3, 0x4}),
			expectedHex: "001234",
		},
		{
			compact:     compactPath(Path{0x1, 0x2, 0x3, 0x4, 0x5}),
			expectedHex: "112345",
		},
		{
			compact:     compactPath(Path{0x1, 0x2, 0x3, 0x4, 0x10}),
			expectedHex: "201234",
		},
		{
			compact:     compactPath(Path{0x1, 0x2, 0x3, 0x4, 0x5, 0x10}),
			expectedHex: "312345",
		},
	}

	for _, r := range res {
		hex := fmt.Sprintf("%x", r.compact)
		if hex != r.expectedHex {
			t.Errorf("expected %s, got %s", r.expectedHex, hex)
		}
	}

}
