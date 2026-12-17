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

package heze

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// validatorPQRegistrationYAML is the spec representation of the struct.
type validatorPQRegistrationYAML struct {
	ValidatorIndex phase0.ValidatorIndex `yaml:"validator_index"`
	PQData         string                `yaml:"pq_data"`
	TargetIndex    phase0.ValidatorIndex `yaml:"target_index"`
	SweepThreshold uint16                `yaml:"sweep_threshold"`
	Slot           phase0.Slot           `yaml:"slot"`
}

// MarshalYAML implements yaml.Marshaler.
func (v *ValidatorPQRegistration) MarshalYAML() ([]byte, error) {
	yamlBytes, err := yaml.MarshalWithOptions(&validatorPQRegistrationYAML{
		ValidatorIndex: v.ValidatorIndex,
		PQData:         fmt.Sprintf("%#x", v.PQData),
		TargetIndex:    v.TargetIndex,
		SweepThreshold: v.SweepThreshold,
		Slot:           v.Slot,
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (v *ValidatorPQRegistration) UnmarshalYAML(input []byte) error {
	var unmarshaled validatorPQRegistrationJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}

	marshaled, err := json.Marshal(&unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return v.UnmarshalJSON(marshaled)
}
