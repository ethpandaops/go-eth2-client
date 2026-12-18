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
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// validatorYAML is the spec representation of the struct.
type validatorYAML struct {
	Version                    uint8  `yaml:"version"`
	PublicKey                  string `yaml:"pubkey"`
	VRFRoot                    string `yaml:"vrf_root"`
	ExecutionAddress           string `yaml:"execution_address"`
	MaxEffectiveBalance        uint64 `yaml:"max_effective_balance"`
	EffectiveBalance           uint64 `yaml:"effective_balance"`
	Slashed                    bool   `yaml:"slashed"`
	ActivationEligibilityEpoch uint64 `yaml:"activation_eligibility_epoch"`
	ActivationEpoch            uint64 `yaml:"activation_epoch"`
	ExitEpoch                  uint64 `yaml:"exit_epoch"`
	WithdrawableEpoch          uint64 `yaml:"withdrawable_epoch"`
}

// MarshalYAML implements yaml.Marshaler.
func (v *Validator) MarshalYAML() ([]byte, error) {
	yamlBytes, err := yaml.MarshalWithOptions(&validatorYAML{
		Version:                    v.ValidatorVersion,
		PublicKey:                  fmt.Sprintf("%#x", v.PublicKey),
		VRFRoot:                    fmt.Sprintf("%#x", v.VRFRoot),
		ExecutionAddress:           fmt.Sprintf("%#x", v.ExecutionAddress),
		MaxEffectiveBalance:        uint64(v.MaxEffectiveBalance),
		EffectiveBalance:           uint64(v.EffectiveBalance),
		Slashed:                    v.Slashed,
		ActivationEligibilityEpoch: uint64(v.ActivationEligibilityEpoch),
		ActivationEpoch:            uint64(v.ActivationEpoch),
		ExitEpoch:                  uint64(v.ExitEpoch),
		WithdrawableEpoch:          uint64(v.WithdrawableEpoch),
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (v *Validator) UnmarshalYAML(input []byte) error {
	var unmarshaled validatorJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return v.UnmarshalJSON(marshaled)
}
