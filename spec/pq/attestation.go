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

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// Attestation is the PQ attestation, with one XMSS signature per attester in validator index order.
type Attestation struct {
	AggregationBits bitfield.Bitlist        `dynssz-max:"MAX_VALIDATORS_PER_COMMITTEE*MAX_COMMITTEES_PER_SLOT" ssz-index:"0" ssz-max:"131072" ssz-type:"progressive-bitlist"`
	Data            *phase0.AttestationData `ssz-index:"1"`
	Signatures      []izar.XMSSSignature    `dynssz-max:"MAX_VALIDATORS_PER_COMMITTEE*MAX_COMMITTEES_PER_SLOT" ssz-index:"2" ssz-max:"131072" ssz-type:"progressive-list"`
	CommitteeBits   bitfield.Bitvector64    `dynssz-size:"MAX_COMMITTEES_PER_SLOT/8"                           ssz-index:"3" ssz-size:"8"`
}

// String returns a string version of the structure.
func (a *Attestation) String() string {
	data, err := yaml.Marshal(a)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}

// CommitteeIndex returns the index of the first committee in the committee bits.
func (a *Attestation) CommitteeIndex() (phase0.CommitteeIndex, error) {
	indices := a.CommitteeBits.BitIndices()
	if len(indices) == 0 {
		return 0, errors.New("no committee index found in committee bits")
	}

	return phase0.CommitteeIndex(indices[0]), nil
}
