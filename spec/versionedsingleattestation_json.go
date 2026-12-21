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

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

// singleAttestationIdentificationJSON contains fields that identify the fork of the single attestation.
type singleAttestationIdentificationJSON struct {
	Signature string `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (v *VersionedSingleAttestation) MarshalJSON() ([]byte, error) {
	switch v.Version {
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra single attestation")
		}

		return json.Marshal(v.Electra)
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu single attestation")
		}

		return json.Marshal(v.Fulu)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas single attestation")
		}

		return json.Marshal(v.Gloas)
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze single attestation")
		}

		return json.Marshal(v.Heze)
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar single attestation")
		}

		return json.Marshal(v.Izar)
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq single attestation")
		}

		return json.Marshal(v.PQ)
	default:
		return nil, fmt.Errorf("unsupported single attestation version %s", v.Version)
	}
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedSingleAttestation) UnmarshalJSON(input []byte) error {
	var id singleAttestationIdentificationJSON
	if err := json.Unmarshal(input, &id); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	v.Electra = nil
	v.Fulu = nil
	v.Gloas = nil
	v.Heze = nil
	v.Izar = nil
	v.PQ = nil

	if isXMSSSignatureJSON(id.Signature) {
		v.Version = DataVersionIzar
		v.Izar = &izar.SingleAttestation{}

		return json.Unmarshal(input, v.Izar)
	}

	v.Version = DataVersionElectra
	v.Electra = &electra.SingleAttestation{}

	return json.Unmarshal(input, v.Electra)
}
