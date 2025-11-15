package pmt

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/go-playground/assert/v2"
)

// TestLeafValue is a test leaf value. It is hashable by returning itself.
type TestLeafValue [30]byte

func (t TestLeafValue) HashForPmt() []byte {
	return t[:]
}

func (t TestLeafValue) Prettify(nIndent int, prefix string) {
	fmt.Printf(strings.Repeat("\t", nIndent)+"value: %x\n", t)
}

func leftPaddedKey(hexString string) [32]byte {
	var res [32]byte
	b, err := hex.DecodeString(hexString)
	if err != nil {
		panic(err)
	}
	copy(res[32-len(b):], b)
	return res
}

func rightPaddedKey(hexString string) [32]byte {
	var res [32]byte
	b, err := hex.DecodeString(hexString)
	if err != nil {
		panic(err)
	}
	copy(res[:len(b)], b)
	return res
}

func randBytes(rng *rand.Rand, n int) []byte {
	res := make([]byte, n)
	rng.Read(res)
	return res
}

func TestConsistencyWithGeth(t *testing.T) {

	rng := rand.New(rand.NewSource(0))

	tests := []struct {
		key   [32]byte
		value []byte
	}{
		{leftPaddedKey("12345678"), randBytes(rng, 0)},
		{leftPaddedKey("12346678"), randBytes(rng, 1)},
		{leftPaddedKey("12347678"), randBytes(rng, 2)},
		{leftPaddedKey("12348678"), randBytes(rng, 30)},
		{leftPaddedKey("12349678"), randBytes(rng, 31)},
		{leftPaddedKey("1234a678"), randBytes(rng, 32)},
		{leftPaddedKey("1234b678"), randBytes(rng, 33)},
		{leftPaddedKey("1234c678"), randBytes(rng, 34)},
		{leftPaddedKey("1234d678"), randBytes(rng, 64)},
		{rightPaddedKey("12345678"), randBytes(rng, 0)},
		{rightPaddedKey("12346678"), randBytes(rng, 1)},
		{rightPaddedKey("12347678"), randBytes(rng, 2)},
		{rightPaddedKey("12348678"), randBytes(rng, 30)},
		{rightPaddedKey("12349678"), randBytes(rng, 31)},
		{rightPaddedKey("1234a678"), randBytes(rng, 32)},
		{rightPaddedKey("1234b678"), randBytes(rng, 33)},
		{rightPaddedKey("1234c678"), randBytes(rng, 34)},
		{rightPaddedKey("1234d678"), randBytes(rng, 64)},
	}

	for i := range tests {
		ok := t.Run(fmt.Sprintf("up-to-step-%v", i), func(t *testing.T) {

			sTrie := trie.NewStackTrie(nil)
			tree := NewTree()

			for j := 0; j <= i; j++ {
				sTrie.Update(tests[j].key[:], tests[j].value)
				tree.SetLeaf(tests[j].key, tests[j].value)
			}

			testedHash := tree.GetRootHash()
			witnessHash := sTrie.Hash()
			fmt.Printf("witnessHash: %x, testedHash: %x\n", witnessHash, common.Hash(testedHash))
			assert.Equal(t, witnessHash, common.Hash(testedHash))
		})

		if !ok {
			t.Fatalf("failed at step %v/%v", i, len(tests))
		}
	}
}

func TestExpandPath(t *testing.T) {

	testCases := []struct {
		path, nibbles string
	}{
		{
			path:    "0x0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			nibbles: "000102030405060708090a0b0c0d0e0f000102030405060708090a0b0c0d0e0f000102030405060708090a0b0c0d0e0f000102030405060708090a0b0c0d0e0f",
		},
	}

	for _, tc := range testCases {

		var (
			path   = hexutil.MustDecode(tc.path)
			res    = expandPath([32]byte(path))
			resHex = fmt.Sprintf("%x", []byte(res))
		)

		if resHex != tc.nibbles {
			t.Errorf("expected %s, got %s", tc.nibbles, resHex)
		}
	}
}
