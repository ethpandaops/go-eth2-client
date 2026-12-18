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
	"github.com/ethpandaops/go-eth2-client/spec/izar"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// IndexedAttestation is the PQ indexed attestation, with one XMSS signature per attesting index.
type IndexedAttestation struct {
	AttestingIndices []uint64                `dynssz-max:"MAX_VALIDATORS_PER_COMMITTEE*MAX_COMMITTEES_PER_SLOT" ssz-index:"0" ssz-max:"131072" ssz-type:"progressive-list"`
	Data             *phase0.AttestationData `ssz-index:"1"`
	Signatures       []izar.XMSSSignature    `dynssz-max:"MAX_VALIDATORS_PER_COMMITTEE*MAX_COMMITTEES_PER_SLOT" ssz-index:"2" ssz-max:"131072" ssz-type:"progressive-list"`
}

// String returns a string version of the structure.
func (a *IndexedAttestation) String() string {
	data, err := yaml.Marshal(a)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
