package pmt

import (
	"fmt"
	"testing"
)

func TestGetShortPathEncodingPrefix(t *testing.T) {

	res := [][2]byte{
		{0b00, getShortPathEncodingPrefix[LeafNode](4)},
		{0b01, getShortPathEncodingPrefix[LeafNode](3)},
		{0b10, getShortPathEncodingPrefix[ExtensionNode](4)},
		{0b11, getShortPathEncodingPrefix[ExtensionNode](3)},
	}

	for _, r := range res {
		if r[0] != r[1] {
			t.Errorf("expected %b, got %b", r[0], r[1])
		}
	}
}

func TestCompactPath(t *testing.T) {

	res := []struct {
		compact     []byte
		expectedHex string
	}{
		{
			compact:     compactPath[LeafNode](Path{0x1, 0x2, 0x3, 0x4}),
			expectedHex: "001234",
		},
		{
			compact:     compactPath[LeafNode](Path{0x1, 0x2, 0x3, 0x4, 0x5}),
			expectedHex: "112345",
		},
		{
			compact:     compactPath[ExtensionNode](Path{0x1, 0x2, 0x3, 0x4}),
			expectedHex: "201234",
		},
		{
			compact:     compactPath[ExtensionNode](Path{0x1, 0x2, 0x3, 0x4, 0x5}),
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
