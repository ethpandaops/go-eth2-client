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
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// AggregateAndProof is the PQ aggregate and proof: the aggregate carries a STARK proof instead of a BLS selection proof.
type AggregateAndProof struct {
	AggregatorIndex phase0.ValidatorIndex
	Aggregate       *Attestation
	Proof           []byte `dynssz-max:"MAX_STARK_PROOF_SIZE" ssz-max:"1048576"`
}

// String returns a string version of the structure.
func (a *AggregateAndProof) String() string {
	data, err := yaml.Marshal(a)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
