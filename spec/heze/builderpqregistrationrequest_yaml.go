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

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// builderPQRegistrationRequestYAML is the spec representation of the struct.
type builderPQRegistrationRequestYAML struct {
	SourceAddress bellatrix.ExecutionAddress `yaml:"source_address"`
	BuilderPubkey phase0.BLSPubKey           `yaml:"builder_pubkey"`
	PQData        string                     `yaml:"pq_data"`
}

// MarshalYAML implements yaml.Marshaler.
func (b *BuilderPQRegistrationRequest) MarshalYAML() ([]byte, error) {
	yamlBytes, err := yaml.MarshalWithOptions(&builderPQRegistrationRequestYAML{
		SourceAddress: b.SourceAddress,
		BuilderPubkey: b.BuilderPubkey,
		PQData:        fmt.Sprintf("%#x", b.PQData),
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (b *BuilderPQRegistrationRequest) UnmarshalYAML(input []byte) error {
	var unmarshaled builderPQRegistrationRequestJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}

	marshaled, err := json.Marshal(&unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return b.UnmarshalJSON(marshaled)
}
