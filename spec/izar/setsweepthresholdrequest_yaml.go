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

// setSweepThresholdRequestYAML is the spec representation of the struct.
type setSweepThresholdRequestYAML struct {
	SourceAddress   string `yaml:"source_address"`
	ValidatorPubkey string `yaml:"validator_pubkey"`
	Threshold       uint64 `yaml:"threshold"`
}

// MarshalYAML implements yaml.Marshaler.
func (s *SetSweepThresholdRequest) MarshalYAML() ([]byte, error) {
	yamlBytes, err := yaml.MarshalWithOptions(&setSweepThresholdRequestYAML{
		SourceAddress:   fmt.Sprintf("%#x", s.SourceAddress),
		ValidatorPubkey: fmt.Sprintf("%#x", s.ValidatorPubkey),
		Threshold:       uint64(s.Threshold),
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (s *SetSweepThresholdRequest) UnmarshalYAML(input []byte) error {
	var unmarshaled setSweepThresholdRequestJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return s.UnmarshalJSON(marshaled)
}
