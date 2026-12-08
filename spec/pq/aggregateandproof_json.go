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

// aggregateAndProofJSON is the spec representation of the struct.
type aggregateAndProofJSON struct {
	AggregatorIndex string       `json:"aggregator_index"`
	Aggregate       *Attestation `json:"aggregate"`
	Proof           string       `json:"proof"`
}

// MarshalJSON implements json.Marshaler.
func (a *AggregateAndProof) MarshalJSON() ([]byte, error) {
	return json.Marshal(&aggregateAndProofJSON{
		AggregatorIndex: fmt.Sprintf("%d", a.AggregatorIndex),
		Aggregate:       a.Aggregate,
		Proof:           fmt.Sprintf("0x%x", a.Proof),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *AggregateAndProof) UnmarshalJSON(input []byte) error {
	var data aggregateAndProofJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.AggregatorIndex == "" {
		return errors.New("aggregator index missing")
	}
	aggregatorIndex, err := strconv.ParseUint(data.AggregatorIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for aggregator index")
	}
	a.AggregatorIndex = phase0.ValidatorIndex(aggregatorIndex)

	if data.Aggregate == nil {
		return errors.New("aggregate missing")
	}
	a.Aggregate = data.Aggregate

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
