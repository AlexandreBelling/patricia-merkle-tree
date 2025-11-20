package pmt

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/go-playground/assert/v2"
)

func keyFromHexString(hexString string) []byte {
	b, err := hex.DecodeString(hexString)
	if err != nil {
		panic(err)
	}
	return b
}

func randBytes(rng *rand.Rand, n int) []byte {
	res := make([]byte, n)
	rng.Read(res)
	return res
}

func TestConsistencyWithGeth(t *testing.T) {

	rng := rand.New(rand.NewSource(0))

	tests := []struct {
		key   []byte
		value []byte
	}{
		{keyFromHexString("00000012346678"), randBytes(rng, 1)},
		{keyFromHexString("00000012347678"), randBytes(rng, 2)},
		{keyFromHexString("00000012348678"), randBytes(rng, 30)},
		{keyFromHexString("00000012349678"), randBytes(rng, 31)},
		{keyFromHexString("0000001234a678"), randBytes(rng, 32)},
		{keyFromHexString("0000001234b678"), randBytes(rng, 33)},
		{keyFromHexString("0000001234c678"), randBytes(rng, 34)},
		{keyFromHexString("0000001234d678"), randBytes(rng, 64)},
		{keyFromHexString("1234667801"), randBytes(rng, 1)},
		{keyFromHexString("1234767802"), randBytes(rng, 2)},
		{keyFromHexString("1234867803"), randBytes(rng, 30)},
		{keyFromHexString("1234967804"), randBytes(rng, 31)},
		{keyFromHexString("1234a67805"), randBytes(rng, 32)},
		{keyFromHexString("1234b67806"), randBytes(rng, 33)},
		{keyFromHexString("1234c67807"), randBytes(rng, 34)},
		{keyFromHexString("1234d67808"), randBytes(rng, 64)},
		{keyFromHexString("1234d67809"), randBytes(rng, 64)},
		{keyFromHexString("1234d6780a"), randBytes(rng, 64)},
		{keyFromHexString("1234d6780b"), randBytes(rng, 64)},
	}

	for i := range tests {
		ok := t.Run(fmt.Sprintf("up-to-step-%v", i), func(t *testing.T) {

			sTrie := trie.NewStackTrie(nil)
			tree := NewTree()

			for j := 0; j <= i; j++ {
				if err := sTrie.Update(tests[j].key[:], tests[j].value); err != nil {
					t.Fatalf("geth error: %v", err.Error())
				}
				tree.SetLeaf(tests[j].key, tests[j].value)
			}

			testedHash := tree.GetRootHash()
			witnessHash := sTrie.Hash()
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
			nibbles: "000102030405060708090a0b0c0d0e0f000102030405060708090a0b0c0d0e0f000102030405060708090a0b0c0d0e0f000102030405060708090a0b0c0d0e0f10",
		},
	}

	for _, tc := range testCases {

		var (
			path   = hexutil.MustDecode(tc.path)
			res    = expandPath(path)
			resHex = fmt.Sprintf("%x", []byte(res))
		)

		if resHex != tc.nibbles {
			t.Errorf("expected %s, got %s", tc.nibbles, resHex)
		}
	}
}
