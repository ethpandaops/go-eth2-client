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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// attesterSlashingIdentificationJSON contains fields that identify the fork of the attester slashing.
type attesterSlashingIdentificationJSON struct {
	Attestation1 *indexedAttestationIdentificationJSON `json:"attestation_1"`
}

// indexedAttestationIdentificationJSON contains fields that identify the fork of the indexed attestation.
type indexedAttestationIdentificationJSON struct {
	Signature json.RawMessage `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (v *VersionedAttesterSlashing) MarshalJSON() ([]byte, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 attester slashing")
		}

		return json.Marshal(v.Phase0)
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair attester slashing")
		}

		return json.Marshal(v.Altair)
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix attester slashing")
		}

		return json.Marshal(v.Bellatrix)
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella attester slashing")
		}

		return json.Marshal(v.Capella)
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb attester slashing")
		}

		return json.Marshal(v.Deneb)
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra attester slashing")
		}

		return json.Marshal(v.Electra)
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu attester slashing")
		}

		return json.Marshal(v.Fulu)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas attester slashing")
		}

		return json.Marshal(v.Gloas)
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze attester slashing")
		}

		return json.Marshal(v.Heze)
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar attester slashing")
		}

		return json.Marshal(v.Izar)
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq attester slashing")
		}

		return json.Marshal(v.PQ)
	default:
		return nil, fmt.Errorf("unsupported attester slashing version %s", v.Version)
	}
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedAttesterSlashing) UnmarshalJSON(input []byte) error {
	var id attesterSlashingIdentificationJSON
	if err := json.Unmarshal(input, &id); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	v.Phase0 = nil
	v.Altair = nil
	v.Bellatrix = nil
	v.Capella = nil
	v.Deneb = nil
	v.Electra = nil
	v.Fulu = nil
	v.Gloas = nil
	v.Heze = nil
	v.Izar = nil
	v.PQ = nil

	// PQ indexed attestations carry one XMSS signature per attesting index.
	if id.Attestation1 != nil && bytes.HasPrefix(bytes.TrimSpace(id.Attestation1.Signature), []byte("[")) {
		v.Version = DataVersionPQ
		v.PQ = &pq.AttesterSlashing{}

		return json.Unmarshal(input, v.PQ)
	}

	// Izar indexed attestations carry no signature.
	if id.Attestation1 != nil && len(id.Attestation1.Signature) == 0 {
		v.Version = DataVersionIzar
		v.Izar = &izar.AttesterSlashing{}

		return json.Unmarshal(input, v.Izar)
	}

	v.Version = DataVersionElectra
	v.Electra = &electra.AttesterSlashing{}

	return json.Unmarshal(input, v.Electra)
}
