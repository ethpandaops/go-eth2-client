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

	"github.com/goccy/go-yaml"
)

// BeaconBlockBody is the PQ beacon block body.
type BeaconBlockBody struct {
	VRFReveal                 VRFProof                   `ssz-index:"0"`
	Graffiti                  [32]byte                   `ssz-index:"2"`
	ProposerSlashings         []*ProposerSlashing        `dynssz-max:"MAX_PROPOSER_SLASHINGS"         ssz-index:"3"  ssz-max:"16"      ssz-type:"progressive-list"`
	AttesterSlashings         []*AttesterSlashing        `dynssz-max:"MAX_ATTESTER_SLASHINGS_ELECTRA" ssz-index:"4"  ssz-max:"1"       ssz-type:"progressive-list"`
	Attestations              []*Attestation             `dynssz-max:"MAX_ATTESTATIONS_PQ"            ssz-index:"5"  ssz-max:"16"      ssz-type:"progressive-list"`
	SignedExecutionPayloadBid *SignedExecutionPayloadBid `ssz-index:"10"`
	ParentExecutionRequests   *ExecutionRequests         `ssz-index:"12"`
	Proof                     []byte                     `dynssz-max:"MAX_STARK_PROOF_SIZE"           ssz-index:"13" ssz-max:"1048576"`
}

// String returns a string version of the structure.
func (b *BeaconBlockBody) String() string {
	data, err := yaml.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
