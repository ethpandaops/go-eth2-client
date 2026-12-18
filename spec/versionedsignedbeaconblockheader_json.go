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

	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// signedBeaconBlockHeaderIdentificationJSON contains fields that identify the fork of the signed beacon block header.
type signedBeaconBlockHeaderIdentificationJSON struct {
	Signature string `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (v *VersionedSignedBeaconBlockHeader) MarshalJSON() ([]byte, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 signed beacon block header")
		}

		return json.Marshal(v.Phase0)
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair signed beacon block header")
		}

		return json.Marshal(v.Altair)
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix signed beacon block header")
		}

		return json.Marshal(v.Bellatrix)
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella signed beacon block header")
		}

		return json.Marshal(v.Capella)
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb signed beacon block header")
		}

		return json.Marshal(v.Deneb)
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra signed beacon block header")
		}

		return json.Marshal(v.Electra)
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu signed beacon block header")
		}

		return json.Marshal(v.Fulu)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas signed beacon block header")
		}

		return json.Marshal(v.Gloas)
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze signed beacon block header")
		}

		return json.Marshal(v.Heze)
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar signed beacon block header")
		}

		return json.Marshal(v.Izar)
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq signed beacon block header")
		}

		return json.Marshal(v.PQ)
	default:
		return nil, fmt.Errorf("unsupported signed beacon block header version %s", v.Version)
	}
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedSignedBeaconBlockHeader) UnmarshalJSON(input []byte) error {
	var id signedBeaconBlockHeaderIdentificationJSON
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

	if isXMSSSignatureJSON(id.Signature) {
		v.Version = DataVersionIzar
		v.Izar = &izar.SignedBeaconBlockHeader{}

		return json.Unmarshal(input, v.Izar)
	}

	v.Version = DataVersionPhase0
	v.Phase0 = &phase0.SignedBeaconBlockHeader{}

	return json.Unmarshal(input, v.Phase0)
}
