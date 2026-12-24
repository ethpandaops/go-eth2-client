// Copyright © 2026 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package izar

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

const (
	// XMSSPubKeySize is the size of an XMSS public key in bytes.
	XMSSPubKeySize = 40
	// XMSSSignatureSize is the size of an XMSS signature in bytes.
	XMSSSignatureSize = 2264
	// VRFRootSize is the size of the root of a VRF tree in bytes, which is also
	// the size of every other node of the tree.
	VRFRootSize = 40
	// VRFProofLength is the number of nodes in a VRF proof: the secret of a
	// leaf followed by the leaf's Merkle branch.
	VRFProofLength = 33
	// DepositPrefixSize is the number of zero bytes that pad an XMSS public key
	// to the size of the BLS public key in a deposit.
	DepositPrefixSize = 8
)

// XMSSPubKey is an XMSS public key.
type XMSSPubKey [XMSSPubKeySize]byte

// XMSSSignature is an XMSS signature.
type XMSSSignature [XMSSSignatureSize]byte

// VRFRoot is the root of a validator's VRF tree.
type VRFRoot [VRFRootSize]byte

// VRFProof is a VRF proof, which takes the place of the RANDAO reveal.
type VRFProof [VRFProofLength][VRFRootSize]byte

// LeafIndex returns the index of the one-time key that made the signature.
func (s *XMSSSignature) LeafIndex() uint32 {
	return binary.LittleEndian.Uint32(s[:4])
}

// IsZero returns true if the signature is all zeros.
func (s *XMSSSignature) IsZero() bool {
	return *s == XMSSSignature{}
}

// DepositPubKey returns the public key as the BLS-sized public key of a deposit.
func (p XMSSPubKey) DepositPubKey() phase0.BLSPubKey {
	var pubkey phase0.BLSPubKey

	copy(pubkey[DepositPrefixSize:], p[:])

	return pubkey
}
func xmssSignaturesToHex(signatures []XMSSSignature) []string {
	res := make([]string, len(signatures))
	for i := range signatures {
		res[i] = fmt.Sprintf("%#x", signatures[i])
	}

	return res
}

func xmssSignaturesFromHex(input []string) ([]XMSSSignature, error) {
	res := make([]XMSSSignature, len(input))
	for i := range input {
		data, err := hex.DecodeString(strings.TrimPrefix(input[i], "0x"))
		if err != nil {
			return nil, fmt.Errorf("invalid value for signature %d: %w", i, err)
		}

		if len(data) != XMSSSignatureSize {
			return nil, fmt.Errorf("incorrect length %d for signature %d", len(data), i)
		}

		copy(res[i][:], data)
	}

	return res, nil
}
