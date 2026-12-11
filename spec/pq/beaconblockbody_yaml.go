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
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// beaconBlockBodyYAML is the spec representation of the struct.
type beaconBlockBodyYAML struct {
	VRFReveal                 []string                   `yaml:"randao_reveal"`
	Graffiti                  string                     `yaml:"graffiti"`
	ProposerSlashings         []*ProposerSlashing        `yaml:"proposer_slashings"`
	AttesterSlashings         []*AttesterSlashing        `yaml:"attester_slashings"`
	Attestations              []*Attestation             `yaml:"attestations"`
	SignedExecutionPayloadBid *SignedExecutionPayloadBid `yaml:"signed_execution_payload_bid"`
	ParentExecutionRequests   *ExecutionRequests         `yaml:"parent_execution_requests"`
	Proof                     string                     `yaml:"proof"`
}

// MarshalYAML implements yaml.Marshaler.
func (b *BeaconBlockBody) MarshalYAML() ([]byte, error) {
	vRFReveal := make([]string, len(b.VRFReveal))
	for i := range b.VRFReveal {
		vRFReveal[i] = fmt.Sprintf("%#x", b.VRFReveal[i])
	}

	proposerSlashings := b.ProposerSlashings
	if proposerSlashings == nil {
		proposerSlashings = []*ProposerSlashing{}
	}

	attesterSlashings := b.AttesterSlashings
	if attesterSlashings == nil {
		attesterSlashings = []*AttesterSlashing{}
	}

	attestations := b.Attestations
	if attestations == nil {
		attestations = []*Attestation{}
	}

	yamlBytes, err := yaml.MarshalWithOptions(&beaconBlockBodyYAML{
		VRFReveal:                 vRFReveal,
		Graffiti:                  fmt.Sprintf("%#x", b.Graffiti),
		ProposerSlashings:         proposerSlashings,
		AttesterSlashings:         attesterSlashings,
		Attestations:              attestations,
		SignedExecutionPayloadBid: b.SignedExecutionPayloadBid,
		ParentExecutionRequests:   b.ParentExecutionRequests,
		Proof:                     fmt.Sprintf("0x%x", b.Proof),
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (b *BeaconBlockBody) UnmarshalYAML(input []byte) error {
	var unmarshaled beaconBlockBodyJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return b.UnmarshalJSON(marshaled)
}
