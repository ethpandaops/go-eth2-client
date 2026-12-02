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

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// executionPayloadEnvelopeYAML is the spec representation of the struct.
type executionPayloadEnvelopeYAML struct {
	Payload               *gloas.ExecutionPayload  `yaml:"payload"`
	ExecutionRequests     *gloas.ExecutionRequests `yaml:"execution_requests"`
	BuilderIndex          uint64                   `yaml:"builder_index"`
	BeaconBlockRoot       string                   `yaml:"beacon_block_root"`
	ParentBeaconBlockRoot string                   `yaml:"parent_beacon_block_root"`
	OmissionClaims        []*OmissionClaim         `yaml:"omission_claims"`
}

// MarshalYAML implements yaml.Marshaler.
func (e *ExecutionPayloadEnvelope) MarshalYAML() ([]byte, error) {
	yamlBytes, err := yaml.MarshalWithOptions(&executionPayloadEnvelopeYAML{
		Payload:               e.Payload,
		ExecutionRequests:     e.ExecutionRequests,
		BuilderIndex:          uint64(e.BuilderIndex),
		BeaconBlockRoot:       fmt.Sprintf("%#x", e.BeaconBlockRoot),
		ParentBeaconBlockRoot: fmt.Sprintf("%#x", e.ParentBeaconBlockRoot),
		OmissionClaims:        e.OmissionClaims,
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (e *ExecutionPayloadEnvelope) UnmarshalYAML(input []byte) error {
	var data executionPayloadEnvelopeJSON
	if err := yaml.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(&data)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return e.UnmarshalJSON(marshaled)
}
