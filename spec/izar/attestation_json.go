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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// attestationJSON is the spec representation of the struct.
type attestationJSON struct {
	AggregationBits string                  `json:"aggregation_bits"`
	Data            *phase0.AttestationData `json:"data"`
	Signature       []string                `json:"signature"`
	CommitteeBits   string                  `json:"committee_bits"`
}

// MarshalJSON implements json.Marshaler.
func (a *Attestation) MarshalJSON() ([]byte, error) {
	return json.Marshal(&attestationJSON{
		AggregationBits: fmt.Sprintf("%#x", a.AggregationBits),
		Data:            a.Data,
		Signature:       xmssSignaturesToHex(a.Signatures),
		CommitteeBits:   fmt.Sprintf("%#x", a.CommitteeBits),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *Attestation) UnmarshalJSON(input []byte) error {
	var data attestationJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.AggregationBits == "" {
		return errors.New("aggregation bits missing")
	}
	aggregationBits, err := hex.DecodeString(strings.TrimPrefix(data.AggregationBits, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for aggregation bits")
	}
	a.AggregationBits = bitfield.Bitlist(aggregationBits)

	if data.Data == nil {
		return errors.New("data missing")
	}
	a.Data = data.Data

	if data.Signature == nil {
		return errors.New("signature missing")
	}
	signatures, err := xmssSignaturesFromHex(data.Signature)
	if err != nil {
		return errors.Wrap(err, "signature")
	}
	a.Signatures = signatures

	if data.CommitteeBits == "" {
		return errors.New("committee bits missing")
	}
	committeeBits, err := hex.DecodeString(strings.TrimPrefix(data.CommitteeBits, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for committee bits")
	}
	a.CommitteeBits = bitfield.Bitvector64(committeeBits)

	return nil
}
