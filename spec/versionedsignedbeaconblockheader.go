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
	"errors"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedSignedBeaconBlockHeader contains a versioned signed beacon block header.
type VersionedSignedBeaconBlockHeader struct {
	Version   DataVersion
	Phase0    *phase0.SignedBeaconBlockHeader
	Altair    *phase0.SignedBeaconBlockHeader
	Bellatrix *phase0.SignedBeaconBlockHeader
	Capella   *phase0.SignedBeaconBlockHeader
	Deneb     *phase0.SignedBeaconBlockHeader
	Electra   *phase0.SignedBeaconBlockHeader
	Fulu      *phase0.SignedBeaconBlockHeader
	Gloas     *phase0.SignedBeaconBlockHeader
	Heze      *phase0.SignedBeaconBlockHeader
	Izar      *izar.SignedBeaconBlockHeader
	PQ        *izar.SignedBeaconBlockHeader
}

// IsEmpty returns true if no fork-specific signed beacon block header is populated.
func (v *VersionedSignedBeaconBlockHeader) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil && v.Capella == nil && v.Deneb == nil &&
		v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedSignedBeaconBlockHeader) String() string {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return ""
		}

		return v.Phase0.String()
	case DataVersionAltair:
		if v.Altair == nil {
			return ""
		}

		return v.Altair.String()
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return ""
		}

		return v.Bellatrix.String()
	case DataVersionCapella:
		if v.Capella == nil {
			return ""
		}

		return v.Capella.String()
	case DataVersionDeneb:
		if v.Deneb == nil {
			return ""
		}

		return v.Deneb.String()
	case DataVersionElectra:
		if v.Electra == nil {
			return ""
		}

		return v.Electra.String()
	case DataVersionFulu:
		if v.Fulu == nil {
			return ""
		}

		return v.Fulu.String()
	case DataVersionGloas:
		if v.Gloas == nil {
			return ""
		}

		return v.Gloas.String()
	case DataVersionHeze:
		if v.Heze == nil {
			return ""
		}

		return v.Heze.String()
	case DataVersionIzar:
		if v.Izar == nil {
			return ""
		}

		return v.Izar.String()
	case DataVersionPQ:
		if v.PQ == nil {
			return ""
		}

		return v.PQ.String()
	default:
		return "unknown version"
	}
}

// Message returns the beacon block header.
func (v *VersionedSignedBeaconBlockHeader) Message() (*phase0.BeaconBlockHeader, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 signed beacon block header")
		}

		return v.Phase0.Message, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair signed beacon block header")
		}

		return v.Altair.Message, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix signed beacon block header")
		}

		return v.Bellatrix.Message, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella signed beacon block header")
		}

		return v.Capella.Message, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb signed beacon block header")
		}

		return v.Deneb.Message, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra signed beacon block header")
		}

		return v.Electra.Message, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu signed beacon block header")
		}

		return v.Fulu.Message, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas signed beacon block header")
		}

		return v.Gloas.Message, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze signed beacon block header")
		}

		return v.Heze.Message, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar signed beacon block header")
		}

		return v.Izar.Message, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq signed beacon block header")
		}

		return v.PQ.Message, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Signature returns the BLS signature of the header.
func (v *VersionedSignedBeaconBlockHeader) Signature() (phase0.BLSSignature, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.BLSSignature{}, errors.New("no phase0 signed beacon block header")
		}

		return v.Phase0.Signature, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.BLSSignature{}, errors.New("no altair signed beacon block header")
		}

		return v.Altair.Signature, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.BLSSignature{}, errors.New("no bellatrix signed beacon block header")
		}

		return v.Bellatrix.Signature, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.BLSSignature{}, errors.New("no capella signed beacon block header")
		}

		return v.Capella.Signature, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.BLSSignature{}, errors.New("no deneb signed beacon block header")
		}

		return v.Deneb.Signature, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.BLSSignature{}, errors.New("no electra signed beacon block header")
		}

		return v.Electra.Signature, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.BLSSignature{}, errors.New("no fulu signed beacon block header")
		}

		return v.Fulu.Signature, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.BLSSignature{}, errors.New("no gloas signed beacon block header")
		}

		return v.Gloas.Signature, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.BLSSignature{}, errors.New("no heze signed beacon block header")
		}

		return v.Heze.Signature, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.BLSSignature{}, errors.New("no izar signed beacon block header")
		}

		return phase0.BLSSignature{}, errors.New("izar signed beacon block headers carry an XMSS signature")
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.BLSSignature{}, errors.New("no pq signed beacon block header")
		}

		return phase0.BLSSignature{}, errors.New("pq signed beacon block headers carry an XMSS signature")
	default:
		return phase0.BLSSignature{}, errors.New("unknown version")
	}
}

// XMSSSignature returns the XMSS signature of the header.
func (v *VersionedSignedBeaconBlockHeader) XMSSSignature() (izar.XMSSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.XMSSSignature{}, fmt.Errorf("no xmss signature in %s", v.Version)
	case DataVersionIzar:
		if v.Izar == nil {
			return izar.XMSSSignature{}, errors.New("no izar signed beacon block header")
		}

		return v.Izar.Signature, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return izar.XMSSSignature{}, errors.New("no pq signed beacon block header")
		}

		return v.PQ.Signature, nil
	default:
		return izar.XMSSSignature{}, errors.New("unknown version")
	}
}
