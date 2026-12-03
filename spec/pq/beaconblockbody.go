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

// BeaconBlockBody is the PQ beacon block body.
type BeaconBlockBody struct {
	VRFReveal                 VRFProof                   `ssz-index:"0"                     ssz-size:"32,32"`
	ETH1Data                  *phase0.ETH1Data           `ssz-index:"1"`
	Graffiti                  [32]byte                   `ssz-index:"2"`
	XMSSProposerSlashings     []*ProposerSlashing        `ssz-index:"3"                     ssz-type:"progressive-list"`
	AttesterSlashings         []*AttesterSlashing        `ssz-index:"4"                     ssz-type:"progressive-list"`
	Attestations              []*Attestation             `ssz-index:"5"                     ssz-type:"progressive-list"`
	Deposits                  []*phase0.Deposit          `ssz-index:"6"                     ssz-type:"progressive-list"`
	SignedExecutionPayloadBid *SignedExecutionPayloadBid `ssz-index:"10"`
	ParentExecutionRequests   *ExecutionRequests         `ssz-index:"12"`
	AttestationProof          []byte                     `dynssz-max:"MAX_STARK_PROOF_SIZE" ssz-index:"13"              ssz-max:"1048576"`
}

// String returns a string version of the structure.
func (b *BeaconBlockBody) String() string {
	data, err := yaml.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
