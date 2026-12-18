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

// validatorPreregistrationYAML is the spec representation of the struct.
type validatorPreregistrationYAML struct {
	PublicKey             string `yaml:"pubkey"`
	WithdrawalCredentials string `yaml:"withdrawal_credentials"`
	VRFRoot               string `yaml:"vrf_root"`
	ExpiryEpoch           uint64 `yaml:"expiry_epoch"`
}

// MarshalYAML implements yaml.Marshaler.
func (v *ValidatorPreregistration) MarshalYAML() ([]byte, error) {
	yamlBytes, err := yaml.MarshalWithOptions(&validatorPreregistrationYAML{
		PublicKey:             fmt.Sprintf("%#x", v.PublicKey),
		WithdrawalCredentials: fmt.Sprintf("%#x", v.WithdrawalCredentials),
		VRFRoot:               fmt.Sprintf("%#x", v.VRFRoot),
		ExpiryEpoch:           uint64(v.ExpiryEpoch),
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (v *ValidatorPreregistration) UnmarshalYAML(input []byte) error {
	var unmarshaled validatorPreregistrationJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return v.UnmarshalJSON(marshaled)
}
