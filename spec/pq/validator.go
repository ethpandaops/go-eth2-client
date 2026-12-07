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

// Validator is the PQ validator record: an XMSS public key and a VRF root in place of the BLS public key.
type Validator struct {
	PublicKey                  XMSSPubKey  `ssz-size:"32"`
	VRFRoot                    phase0.Root `ssz-size:"32"`
	WithdrawalCredentials      []byte      `ssz-size:"32"`
	EffectiveBalance           phase0.Gwei
	Slashed                    bool
	ActivationEligibilityEpoch phase0.Epoch
	ActivationEpoch            phase0.Epoch
	ExitEpoch                  phase0.Epoch
	WithdrawableEpoch          phase0.Epoch
}

// String returns a string version of the structure.
func (v *Validator) String() string {
	data, err := yaml.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}

// Legacy returns the validator as a phase0 validator, with its XMSS public key
// mapped to the deposit public key.
func (v *Validator) Legacy() *phase0.Validator {
	return &phase0.Validator{
		PublicKey:                  v.PublicKey.DepositPubKey(),
		WithdrawalCredentials:      v.WithdrawalCredentials,
		EffectiveBalance:           v.EffectiveBalance,
		Slashed:                    v.Slashed,
		ActivationEligibilityEpoch: v.ActivationEligibilityEpoch,
		ActivationEpoch:            v.ActivationEpoch,
		ExitEpoch:                  v.ExitEpoch,
		WithdrawableEpoch:          v.WithdrawableEpoch,
	}
}

// LegacyValidators returns the validators as phase0 validators.
func LegacyValidators(validators []*Validator) []*phase0.Validator {
	legacy := make([]*phase0.Validator, len(validators))
	for i, validator := range validators {
		legacy[i] = validator.Legacy()
	}

	return legacy
}
