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

package pq

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

func xmssSignaturesToHex(signatures []izar.XMSSSignature) []string {
	res := make([]string, len(signatures))
	for i := range signatures {
		res[i] = fmt.Sprintf("%#x", signatures[i])
	}

	return res
}

func xmssSignaturesFromHex(input []string) ([]izar.XMSSSignature, error) {
	res := make([]izar.XMSSSignature, len(input))
	for i := range input {
		data, err := hex.DecodeString(strings.TrimPrefix(input[i], "0x"))
		if err != nil {
			return nil, fmt.Errorf("invalid value for signature %d: %w", i, err)
		}

		if len(data) != izar.XMSSSignatureSize {
			return nil, fmt.Errorf("incorrect length %d for signature %d", len(data), i)
		}

		copy(res[i][:], data)
	}

	return res, nil
}
