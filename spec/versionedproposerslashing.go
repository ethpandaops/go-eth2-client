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

	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedProposerSlashing contains a versioned proposer slashing.
type VersionedProposerSlashing struct {
	Version   DataVersion
	Phase0    *phase0.ProposerSlashing
	Altair    *phase0.ProposerSlashing
	Bellatrix *phase0.ProposerSlashing
	Capella   *phase0.ProposerSlashing
	Deneb     *phase0.ProposerSlashing
	Electra   *phase0.ProposerSlashing
	Fulu      *phase0.ProposerSlashing
	Gloas     *phase0.ProposerSlashing
	Heze      *phase0.ProposerSlashing
	Izar      *izar.ProposerSlashing
	PQ        *izar.ProposerSlashing
}

// IsEmpty returns true if no fork-specific proposer slashing is populated.
func (v *VersionedProposerSlashing) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil && v.Capella == nil && v.Deneb == nil &&
		v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedProposerSlashing) String() string {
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

// SignedHeader1 returns the first signed beacon block header.
func (v *VersionedProposerSlashing) SignedHeader1() (*VersionedSignedBeaconBlockHeader, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionPhase0,
			Phase0:  v.Phase0.SignedHeader1,
		}, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionAltair,
			Altair:  v.Altair.SignedHeader1,
		}, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version:   DataVersionBellatrix,
			Bellatrix: v.Bellatrix.SignedHeader1,
		}, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionCapella,
			Capella: v.Capella.SignedHeader1,
		}, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionDeneb,
			Deneb:   v.Deneb.SignedHeader1,
		}, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionElectra,
			Electra: v.Electra.SignedHeader1,
		}, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionFulu,
			Fulu:    v.Fulu.SignedHeader1,
		}, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.SignedHeader1,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionHeze,
			Heze:    v.Heze.SignedHeader1,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionIzar,
			Izar:    v.Izar.SignedHeader1,
		}, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionPQ,
			PQ:      v.PQ.SignedHeader1,
		}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// SignedHeader2 returns the second signed beacon block header.
func (v *VersionedProposerSlashing) SignedHeader2() (*VersionedSignedBeaconBlockHeader, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionPhase0,
			Phase0:  v.Phase0.SignedHeader2,
		}, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionAltair,
			Altair:  v.Altair.SignedHeader2,
		}, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version:   DataVersionBellatrix,
			Bellatrix: v.Bellatrix.SignedHeader2,
		}, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionCapella,
			Capella: v.Capella.SignedHeader2,
		}, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionDeneb,
			Deneb:   v.Deneb.SignedHeader2,
		}, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionElectra,
			Electra: v.Electra.SignedHeader2,
		}, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionFulu,
			Fulu:    v.Fulu.SignedHeader2,
		}, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.SignedHeader2,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionHeze,
			Heze:    v.Heze.SignedHeader2,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionIzar,
			Izar:    v.Izar.SignedHeader2,
		}, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq proposer slashing")
		}

		return &VersionedSignedBeaconBlockHeader{
			Version: DataVersionPQ,
			PQ:      v.PQ.SignedHeader2,
		}, nil
	default:
		return nil, errors.New("unknown version")
	}
}
