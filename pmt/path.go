package pmt

import "fmt"

// expandPath returns the full path of the node under the given path prefix in
// nibble form.
func expandPath(key []byte) Path {
	res := make(Path, len(key)*2+1)
	for i := range key {
		res[2*i+1] = key[i] & 0x0f
		res[2*i] = key[i] >> 4
	}
	res[len(res)-1] = 16
	return res
}

// String writes the key in hexadecimal form. With a possibly odd number of
// nibble.
func (p Path) String() string {
	var res string
	for _, c := range p {
		res += fmt.Sprintf("%x", c)
	}
	return res
}

// Equal returns true if the two paths are equal.
func (p Path) Equal(other Path) bool {
	if len(p) != len(other) {
		return false
	}
	for i := range p {
		if p[i] != other[i] {
			return false
		}
	}
	return true
}

// getCommonPathPrefix returns the common prefix of the 2 provided paths and
// returns an empty path if they don't have a common prefix. The two path are
// expected to share the same length.
func getCommonPathPrefix(p1, p2 Path) Path {
	var res Path
	for i := 0; i < len(p1); i++ {
		if p1[i] != p2[i] {
			break
		}
		res = append(res, p1[i])
	}
	return res
}

// AppendPath appends the provided path to the current path.
func (p Path) AppendPath(other Path) Path {
	res := make(Path, len(p)+len(other))
	copy(res, p)
	copy(res[len(p):], other)
	return res
}

// HasPrefix returns true if the provided prefix is actually a prefix of the
// receiver's path.
func (p Path) HasPrefix(prefix Path) bool {
	return len(p) >= len(prefix) && p[:len(prefix)].Equal(prefix)
}

// Less returns true if the current path is less than the provided path.
func (p Path) Less(other Path) bool {
	return p.String() < other.String()
}
