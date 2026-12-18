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

package spec

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

// versionedSignedProposerPreferencesJSON is the spec representation of the struct.
type versionedSignedProposerPreferencesJSON struct {
	Version DataVersion     `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// signedProposerPreferencesIdentificationJSON contains fields that identify unversioned preferences.
type signedProposerPreferencesIdentificationJSON struct {
	Message   *json.RawMessage `json:"message"`
	Signature string           `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (v *VersionedSignedProposerPreferences) MarshalJSON() ([]byte, error) {
	var data any

	switch v.Version {
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas signed proposer preferences")
		}

		data = v.Gloas
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze signed proposer preferences")
		}

		data = v.Heze
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar signed proposer preferences")
		}

		data = v.Izar
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq signed proposer preferences")
		}

		data = v.PQ
	default:
		return nil, fmt.Errorf("unsupported signed proposer preferences version %s", v.Version)
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return json.Marshal(&versionedSignedProposerPreferencesJSON{
		Version: v.Version,
		Data:    encoded,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedSignedProposerPreferences) UnmarshalJSON(input []byte) error {
	var id signedProposerPreferencesIdentificationJSON
	if err := json.Unmarshal(input, &id); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	var wrapper versionedSignedProposerPreferencesJSON
	if err := json.Unmarshal(input, &wrapper); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	version := wrapper.Version
	data := []byte(wrapper.Data)

	if id.Message != nil {
		version = DataVersionGloas
		data = input
	}

	if id.Message != nil && isXMSSSignatureJSON(id.Signature) {
		version = DataVersionIzar
	}

	if version == DataVersionUnknown {
		return errors.New("version missing")
	}

	if len(data) == 0 || string(data) == "null" {
		return errors.New("data missing")
	}

	v.Version = version
	v.Gloas = nil
	v.Heze = nil
	v.Izar = nil
	v.PQ = nil

	switch version {
	case DataVersionGloas:
		v.Gloas = &gloas.SignedProposerPreferences{}

		return json.Unmarshal(data, v.Gloas)
	case DataVersionHeze:
		v.Heze = &gloas.SignedProposerPreferences{}

		return json.Unmarshal(data, v.Heze)
	case DataVersionIzar:
		v.Izar = &izar.SignedProposerPreferences{}

		return json.Unmarshal(data, v.Izar)
	case DataVersionPQ:
		v.PQ = &izar.SignedProposerPreferences{}

		return json.Unmarshal(data, v.PQ)
	default:
		return fmt.Errorf("unsupported signed proposer preferences version %s", version)
	}
}
