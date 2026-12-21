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
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// Validator is Izar's validator record, which Izar keeps: an XMSS public key and a VRF root in place of the BLS
// public key, and an execution address and maximum effective balance in place of the withdrawal credentials.
type Validator struct {
	ValidatorVersion           uint8                      `ssz-index:"0"`
	PublicKey                  XMSSPubKey                 `ssz-index:"1"`
	VRFRoot                    VRFRoot                    `ssz-index:"2"`
	ExecutionAddress           bellatrix.ExecutionAddress `ssz-index:"3"`
	MaxEffectiveBalance        phase0.Gwei                `ssz-index:"4"`
	EffectiveBalance           phase0.Gwei                `ssz-index:"5"`
	Slashed                    bool                       `ssz-index:"6"`
	ActivationEligibilityEpoch phase0.Epoch               `ssz-index:"7"`
	ActivationEpoch            phase0.Epoch               `ssz-index:"8"`
	ExitEpoch                  phase0.Epoch               `ssz-index:"9"`
	WithdrawableEpoch          phase0.Epoch               `ssz-index:"10"`
}

// String returns a string version of the structure.
func (v *Validator) String() string {
	data, err := yaml.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
