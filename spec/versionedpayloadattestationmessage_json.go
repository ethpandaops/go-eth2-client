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
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// versionedPayloadAttestationMessageJSON is the beacon-API representation of a
// versioned payload attestation message: {"version": "...", "data": {...}}.
type versionedPayloadAttestationMessageJSON struct {
	Version DataVersion     `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// payloadAttestationMessageIdentificationJSON contains the fields that tell a
// bare payload attestation message from the versioned form, and identify its fork.
type payloadAttestationMessageIdentificationJSON struct {
	ValidatorIndex *string `json:"validator_index"`
	Signature      string  `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (v *VersionedPayloadAttestationMessage) MarshalJSON() ([]byte, error) {
	var data any

	switch v.Version {
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas payload attestation message")
		}

		data = v.Gloas
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze payload attestation message")
		}

		data = v.Heze
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq payload attestation message")
		}

		data = v.PQ
	default:
		return nil, fmt.Errorf("unsupported payload attestation message version %s", v.Version)
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return json.Marshal(&versionedPayloadAttestationMessageJSON{
		Version: v.Version,
		Data:    encoded,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
//
// It reads the versioned form, {"version": "...", "data": {...}}, into the field
// of that fork.  A bare message is accepted as well, for nodes that do not wrap
// it.  The message itself has a data key, so the two are told apart by the
// validator index only a bare message has; a bare message is taken to be PQ if it
// carries an XMSS signature and Gloas otherwise, as Heze has the Gloas shape.
func (v *VersionedPayloadAttestationMessage) UnmarshalJSON(input []byte) error {
	var id payloadAttestationMessageIdentificationJSON
	if err := json.Unmarshal(input, &id); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	var (
		version DataVersion
		data    []byte
	)

	if id.ValidatorIndex != nil {
		version = DataVersionGloas
		if isXMSSSignatureJSON(id.Signature) {
			version = DataVersionPQ
		}

		data = input
	} else {
		var wrapper versionedPayloadAttestationMessageJSON
		if err := json.Unmarshal(input, &wrapper); err != nil {
			return errors.Join(errors.New("invalid JSON"), err)
		}

		if wrapper.Version == DataVersionUnknown {
			return errors.New("version missing")
		}

		if len(wrapper.Data) == 0 || string(wrapper.Data) == "null" {
			return errors.New("data missing")
		}

		version = wrapper.Version
		data = wrapper.Data
	}

	v.Version = version
	v.Gloas = nil
	v.Heze = nil
	v.PQ = nil

	switch version {
	case DataVersionGloas:
		v.Gloas = &gloas.PayloadAttestationMessage{}

		return json.Unmarshal(data, v.Gloas)
	case DataVersionHeze:
		v.Heze = &gloas.PayloadAttestationMessage{}

		return json.Unmarshal(data, v.Heze)
	case DataVersionPQ:
		v.PQ = &pq.PayloadAttestationMessage{}

		return json.Unmarshal(data, v.PQ)
	default:
		return fmt.Errorf("unsupported payload attestation message version %s", version)
	}
}
