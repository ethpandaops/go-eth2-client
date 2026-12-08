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
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// indexedAttestationJSON is the spec representation of the struct.
type indexedAttestationJSON struct {
	AttestingIndices []string                `json:"attesting_indices"`
	Data             *phase0.AttestationData `json:"data"`
	Proof            string                  `json:"proof"`
}

// MarshalJSON implements json.Marshaler.
func (a *IndexedAttestation) MarshalJSON() ([]byte, error) {
	attestingIndices := make([]string, len(a.AttestingIndices))
	for i := range a.AttestingIndices {
		attestingIndices[i] = fmt.Sprintf("%d", a.AttestingIndices[i])
	}

	return json.Marshal(&indexedAttestationJSON{
		AttestingIndices: attestingIndices,
		Data:             a.Data,
		Proof:            fmt.Sprintf("0x%x", a.Proof),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *IndexedAttestation) UnmarshalJSON(input []byte) error {
	var data indexedAttestationJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.AttestingIndices == nil {
		return errors.New("attesting indices missing")
	}
	a.AttestingIndices = make([]uint64, len(data.AttestingIndices))
	for i := range data.AttestingIndices {
		value, err := strconv.ParseUint(data.AttestingIndices[i], 10, 64)
		if err != nil {
			return errors.Wrap(err, "invalid value for attesting indices")
		}
		a.AttestingIndices[i] = value
	}

	if data.Data == nil {
		return errors.New("data missing")
	}
	a.Data = data.Data

	if data.Proof == "" {
		return errors.New("proof missing")
	}
	proof, err := hex.DecodeString(strings.TrimPrefix(data.Proof, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for proof")
	}
	a.Proof = proof

	return nil
}
