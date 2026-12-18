// Copyright © 2021 - 2026 Attestant Limited.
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

	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// VersionedBeaconBlock contains a versioned beacon block.
type VersionedBeaconBlock struct {
	Version   DataVersion
	Phase0    *phase0.BeaconBlock
	Altair    *altair.BeaconBlock
	Bellatrix *bellatrix.BeaconBlock
	Capella   *capella.BeaconBlock
	Deneb     *deneb.BeaconBlock
	Electra   *electra.BeaconBlock
	Fulu      *electra.BeaconBlock
	Gloas     *gloas.BeaconBlock
	Heze      *heze.BeaconBlock
	Izar      *izar.BeaconBlock
	PQ        *pq.BeaconBlock
}

// IsEmpty returns true if there is no block.
func (v *VersionedBeaconBlock) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil && v.Capella == nil &&
		v.Deneb == nil && v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// Slot returns the slot of the beacon block.
func (v *VersionedBeaconBlock) Slot() (phase0.Slot, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 block")
		}

		return v.Phase0.Slot, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair block")
		}

		return v.Altair.Slot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Slot, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella block")
		}

		return v.Capella.Slot, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb block")
		}

		return v.Deneb.Slot, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra block")
		}

		return v.Electra.Slot, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu block")
		}

		return v.Fulu.Slot, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas block")
		}

		return v.Gloas.Slot, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze block")
		}

		return v.Heze.Slot, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar block")
		}

		return v.Izar.Slot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq block")
		}

		return v.PQ.Slot, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// RandaoReveal returns the RANDAO reveal of the beacon block.
//
//nolint:gocyclo
func (v *VersionedBeaconBlock) RandaoReveal() (phase0.BLSSignature, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.BLSSignature{}, errors.New("no phase0 block")
		}

		if v.Phase0.Body == nil {
			return phase0.BLSSignature{}, errors.New("no phase0 block body")
		}

		return v.Phase0.Body.RANDAOReveal, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.BLSSignature{}, errors.New("no altair block")
		}

		if v.Altair.Body == nil {
			return phase0.BLSSignature{}, errors.New("no altair block body")
		}

		return v.Altair.Body.RANDAOReveal, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.BLSSignature{}, errors.New("no bellatrix block")
		}

		if v.Bellatrix.Body == nil {
			return phase0.BLSSignature{}, errors.New("no bellatrix block body")
		}

		return v.Bellatrix.Body.RANDAOReveal, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.BLSSignature{}, errors.New("no capella block")
		}

		if v.Capella.Body == nil {
			return phase0.BLSSignature{}, errors.New("no capella block body")
		}

		return v.Capella.Body.RANDAOReveal, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.BLSSignature{}, errors.New("no deneb block")
		}

		if v.Deneb.Body == nil {
			return phase0.BLSSignature{}, errors.New("no deneb block body")
		}

		return v.Deneb.Body.RANDAOReveal, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.BLSSignature{}, errors.New("no electra block")
		}

		if v.Electra.Body == nil {
			return phase0.BLSSignature{}, errors.New("no electra block body")
		}

		return v.Electra.Body.RANDAOReveal, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.BLSSignature{}, errors.New("no fulu block")
		}

		if v.Fulu.Body == nil {
			return phase0.BLSSignature{}, errors.New("no fulu block body")
		}

		return v.Fulu.Body.RANDAOReveal, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.BLSSignature{}, errors.New("no gloas block")
		}
		if v.Gloas.Body == nil {
			return phase0.BLSSignature{}, errors.New("no gloas block body")
		}

		return v.Gloas.Body.RANDAOReveal, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.BLSSignature{}, errors.New("no heze block")
		}
		if v.Heze.Body == nil {
			return phase0.BLSSignature{}, errors.New("no heze block body")
		}

		return v.Heze.Body.RANDAOReveal, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.BLSSignature{}, errors.New("no izar block")
		}
		if v.Izar.Body == nil {
			return phase0.BLSSignature{}, errors.New("no izar block body")
		}

		return phase0.BLSSignature{}, errors.New("izar blocks carry a VRF proof as RANDAO reveal")
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.BLSSignature{}, errors.New("no pq block")
		}
		if v.PQ.Body == nil {
			return phase0.BLSSignature{}, errors.New("no pq block body")
		}

		return phase0.BLSSignature{}, errors.New("pq blocks carry a VRF proof as RANDAO reveal")
	default:
		return phase0.BLSSignature{}, errors.New("unknown version")
	}
}

// Graffiti returns the graffiti of the beacon block.
//
//nolint:gocyclo
func (v *VersionedBeaconBlock) Graffiti() ([32]byte, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return [32]byte{}, errors.New("no phase0 block")
		}

		if v.Phase0.Body == nil {
			return [32]byte{}, errors.New("no phase0 block body")
		}

		return v.Phase0.Body.Graffiti, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return [32]byte{}, errors.New("no altair block")
		}

		if v.Altair.Body == nil {
			return [32]byte{}, errors.New("no altair block body")
		}

		return v.Altair.Body.Graffiti, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return [32]byte{}, errors.New("no bellatrix block")
		}

		if v.Bellatrix.Body == nil {
			return [32]byte{}, errors.New("no bellatrix block body")
		}

		return v.Bellatrix.Body.Graffiti, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return [32]byte{}, errors.New("no capella block")
		}

		if v.Capella.Body == nil {
			return [32]byte{}, errors.New("no capella block body")
		}

		return v.Capella.Body.Graffiti, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return [32]byte{}, errors.New("no deneb block")
		}

		if v.Deneb.Body == nil {
			return [32]byte{}, errors.New("no deneb block body")
		}

		return v.Deneb.Body.Graffiti, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return [32]byte{}, errors.New("no electra block")
		}

		if v.Electra.Body == nil {
			return [32]byte{}, errors.New("no electra block body")
		}

		return v.Electra.Body.Graffiti, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return [32]byte{}, errors.New("no fulu block")
		}

		if v.Fulu.Body == nil {
			return [32]byte{}, errors.New("no fulu block body")
		}

		return v.Fulu.Body.Graffiti, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return [32]byte{}, errors.New("no gloas block")
		}
		if v.Gloas.Body == nil {
			return [32]byte{}, errors.New("no gloas block body")
		}

		return v.Gloas.Body.Graffiti, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return [32]byte{}, errors.New("no heze block")
		}
		if v.Heze.Body == nil {
			return [32]byte{}, errors.New("no heze block body")
		}

		return v.Heze.Body.Graffiti, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return [32]byte{}, errors.New("no izar block")
		}
		if v.Izar.Body == nil {
			return [32]byte{}, errors.New("no izar block body")
		}

		return v.Izar.Body.Graffiti, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return [32]byte{}, errors.New("no pq block")
		}
		if v.PQ.Body == nil {
			return [32]byte{}, errors.New("no pq block body")
		}

		return v.PQ.Body.Graffiti, nil
	default:
		return [32]byte{}, errors.New("unknown version")
	}
}

// ProposerIndex returns the proposer index of the beacon block.
func (v *VersionedBeaconBlock) ProposerIndex() (phase0.ValidatorIndex, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 block")
		}

		return v.Phase0.ProposerIndex, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair block")
		}

		return v.Altair.ProposerIndex, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix block")
		}

		return v.Bellatrix.ProposerIndex, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella block")
		}

		return v.Capella.ProposerIndex, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb block")
		}

		return v.Deneb.ProposerIndex, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra block")
		}

		return v.Electra.ProposerIndex, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu block")
		}

		return v.Fulu.ProposerIndex, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas block")
		}

		return v.Gloas.ProposerIndex, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze block")
		}

		return v.Heze.ProposerIndex, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar block")
		}

		return v.Izar.ProposerIndex, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq block")
		}

		return v.PQ.ProposerIndex, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// Root returns the root of the beacon block.
func (v *VersionedBeaconBlock) Root() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.HashTreeRoot()
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.HashTreeRoot()
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.HashTreeRoot()
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.HashTreeRoot()
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.HashTreeRoot()
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.HashTreeRoot()
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.HashTreeRoot()
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.HashTreeRoot()
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.HashTreeRoot()
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.HashTreeRoot()
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.HashTreeRoot()
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// BodyRoot returns the body root of the beacon block.
//
//nolint:gocyclo
func (v *VersionedBeaconBlock) BodyRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		if v.Phase0.Body == nil {
			return phase0.Root{}, errors.New("no phase0 block body")
		}

		return v.Phase0.Body.HashTreeRoot()
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		if v.Altair.Body == nil {
			return phase0.Root{}, errors.New("no altair block body")
		}

		return v.Altair.Body.HashTreeRoot()
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		if v.Bellatrix.Body == nil {
			return phase0.Root{}, errors.New("no bellatrix block body")
		}

		return v.Bellatrix.Body.HashTreeRoot()
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		if v.Capella.Body == nil {
			return phase0.Root{}, errors.New("no capella block body")
		}

		return v.Capella.Body.HashTreeRoot()
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		if v.Deneb.Body == nil {
			return phase0.Root{}, errors.New("no deneb block body")
		}

		return v.Deneb.Body.HashTreeRoot()
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		if v.Electra.Body == nil {
			return phase0.Root{}, errors.New("no electra block body")
		}

		return v.Electra.Body.HashTreeRoot()
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		if v.Fulu.Body == nil {
			return phase0.Root{}, errors.New("no fulu block body")
		}

		return v.Fulu.Body.HashTreeRoot()
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}
		if v.Gloas.Body == nil {
			return phase0.Root{}, errors.New("no gloas block body")
		}

		return v.Gloas.Body.HashTreeRoot()
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Root{}, errors.New("no heze block")
		}
		if v.Heze.Body == nil {
			return phase0.Root{}, errors.New("no heze block body")
		}

		return v.Heze.Body.HashTreeRoot()
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Root{}, errors.New("no izar block")
		}
		if v.Izar.Body == nil {
			return phase0.Root{}, errors.New("no izar block body")
		}

		return v.Izar.Body.HashTreeRoot()
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Root{}, errors.New("no pq block")
		}
		if v.PQ.Body == nil {
			return phase0.Root{}, errors.New("no pq block body")
		}

		return v.PQ.Body.HashTreeRoot()
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// ParentRoot returns the parent root of the beacon block.
func (v *VersionedBeaconBlock) ParentRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.ParentRoot, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.ParentRoot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.ParentRoot, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.ParentRoot, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.ParentRoot, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.ParentRoot, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.ParentRoot, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.ParentRoot, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.ParentRoot, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.ParentRoot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.ParentRoot, nil
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// StateRoot returns the state root of the beacon block.
func (v *VersionedBeaconBlock) StateRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.StateRoot, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.StateRoot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.StateRoot, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.StateRoot, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.StateRoot, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.StateRoot, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.StateRoot, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.StateRoot, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.StateRoot, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.StateRoot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.StateRoot, nil
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// Attestations returns the attestations of the beacon block.
//
//nolint:gocyclo
func (v *VersionedBeaconBlock) Attestations() ([]VersionedAttestation, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Phase0.Body.Attestations))
		for i, attestation := range v.Phase0.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionPhase0,
				Phase0:  attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Body == nil {
			return nil, errors.New("no altair block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Altair.Body.Attestations))
		for i, attestation := range v.Altair.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionAltair,
				Altair:  attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Bellatrix.Body.Attestations))
		for i, attestation := range v.Bellatrix.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version:   DataVersionBellatrix,
				Bellatrix: attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Capella.Body.Attestations))
		for i, attestation := range v.Capella.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionCapella,
				Capella: attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Deneb.Body.Attestations))
		for i, attestation := range v.Deneb.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionDeneb,
				Deneb:   attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Electra.Body.Attestations))
		for i, attestation := range v.Electra.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionElectra,
				Electra: attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Fulu.Body.Attestations))
		for i, attestation := range v.Fulu.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionFulu,
				Fulu:    attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Body == nil {
			return nil, errors.New("no gloas block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Gloas.Body.Attestations))
		for i, attestation := range v.Gloas.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionGloas,
				Gloas:   attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Body == nil {
			return nil, errors.New("no heze block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Heze.Body.Attestations))
		for i, attestation := range v.Heze.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionHeze,
				Heze:    attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Body == nil {
			return nil, errors.New("no izar block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.Izar.Body.Attestations))
		for i, attestation := range v.Izar.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionIzar,
				Izar:    attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Body == nil {
			return nil, errors.New("no pq block")
		}

		versionedAttestations := make([]VersionedAttestation, len(v.PQ.Body.Attestations))
		for i, attestation := range v.PQ.Body.Attestations {
			versionedAttestations[i] = VersionedAttestation{
				Version: DataVersionPQ,
				PQ:      attestation,
			}
		}

		return versionedAttestations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// AttesterSlashings returns the attester slashings of the beacon block.
//
//nolint:gocyclo
func (v *VersionedBeaconBlock) AttesterSlashings() ([]VersionedAttesterSlashing, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Phase0.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Phase0.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionPhase0,
				Phase0:  attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Body == nil {
			return nil, errors.New("no altair block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Altair.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Altair.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionAltair,
				Altair:  attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Bellatrix.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Bellatrix.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version:   DataVersionBellatrix,
				Bellatrix: attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Capella.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Capella.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionCapella,
				Capella: attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Deneb.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Deneb.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionDeneb,
				Deneb:   attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Electra.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Electra.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionElectra,
				Electra: attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Fulu.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Fulu.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionFulu,
				Fulu:    attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Body == nil {
			return nil, errors.New("no gloas block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Gloas.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Gloas.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionGloas,
				Gloas:   attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Body == nil {
			return nil, errors.New("no heze block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Heze.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Heze.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionHeze,
				Heze:    attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Body == nil {
			return nil, errors.New("no izar block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Izar.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Izar.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionIzar,
				Izar:    attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Body == nil {
			return nil, errors.New("no pq block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.PQ.Body.AttesterSlashings))
		for i, attesterSlashing := range v.PQ.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionPQ,
				PQ:      attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ProposerSlashings returns the proposer slashings of the beacon block.
//
//nolint:gocyclo
func (v *VersionedBeaconBlock) ProposerSlashings() ([]VersionedProposerSlashing, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Phase0.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Phase0.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionPhase0,
				Phase0:  proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Body == nil {
			return nil, errors.New("no altair block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Altair.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Altair.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionAltair,
				Altair:  proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Bellatrix.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Bellatrix.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version:   DataVersionBellatrix,
				Bellatrix: proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Capella.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Capella.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionCapella,
				Capella: proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Deneb.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Deneb.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionDeneb,
				Deneb:   proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Electra.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Electra.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionElectra,
				Electra: proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Fulu.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Fulu.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionFulu,
				Fulu:    proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Body == nil {
			return nil, errors.New("no gloas block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Gloas.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Gloas.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionGloas,
				Gloas:   proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Body == nil {
			return nil, errors.New("no heze block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Heze.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Heze.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionHeze,
				Heze:    proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Body == nil {
			return nil, errors.New("no izar block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Izar.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Izar.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionIzar,
				Izar:    proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Body == nil {
			return nil, errors.New("no pq block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.PQ.Body.ProposerSlashings))
		for i, proposerSlashing := range v.PQ.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionPQ,
				PQ:      proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// SignedExecutionPayloadBid returns the execution payload bid of the beacon block.
func (v *VersionedBeaconBlock) SignedExecutionPayloadBid() (*VersionedSignedExecutionPayloadBid, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("no signed execution payload bid in phase0")
	case DataVersionAltair:
		return nil, errors.New("no signed execution payload bid in altair")
	case DataVersionBellatrix:
		return nil, errors.New("no signed execution payload bid in bellatrix")
	case DataVersionCapella:
		return nil, errors.New("no signed execution payload bid in capella")
	case DataVersionDeneb:
		return nil, errors.New("no signed execution payload bid in deneb")
	case DataVersionElectra:
		return nil, errors.New("no signed execution payload bid in electra")
	case DataVersionFulu:
		return nil, errors.New("no signed execution payload bid in fulu")
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.Body.SignedExecutionPayloadBid,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Body == nil {
			return nil, errors.New("no heze block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionHeze,
			Heze:    v.Heze.Body.SignedExecutionPayloadBid,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Body == nil {
			return nil, errors.New("no izar block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionIzar,
			Izar:    v.Izar.Body.SignedExecutionPayloadBid,
		}, nil

	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Body == nil {
			return nil, errors.New("no pq block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionPQ,
			PQ:      v.PQ.Body.SignedExecutionPayloadBid,
		}, nil

	default:
		return nil, errors.New("unknown version")
	}
}

// ParentExecutionRequests returns the execution requests of the parent payload carried by the beacon block.
func (v *VersionedBeaconBlock) ParentExecutionRequests() (*VersionedExecutionRequests, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("no parent execution requests in phase0")
	case DataVersionAltair:
		return nil, errors.New("no parent execution requests in altair")
	case DataVersionBellatrix:
		return nil, errors.New("no parent execution requests in bellatrix")
	case DataVersionCapella:
		return nil, errors.New("no parent execution requests in capella")
	case DataVersionDeneb:
		return nil, errors.New("no parent execution requests in deneb")
	case DataVersionElectra:
		return nil, errors.New("no parent execution requests in electra")
	case DataVersionFulu:
		return nil, errors.New("no parent execution requests in fulu")
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.Body.ParentExecutionRequests,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Body == nil {
			return nil, errors.New("no heze block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionHeze,
			Heze:    v.Heze.Body.ParentExecutionRequests,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Body == nil {
			return nil, errors.New("no izar block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionIzar,
			Izar:    v.Izar.Body.ParentExecutionRequests,
		}, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Body == nil {
			return nil, errors.New("no pq block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionPQ,
			PQ:      v.PQ.Body.ParentExecutionRequests,
		}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ExecutionPayload returns the execution payload of the beacon block.
func (v *VersionedBeaconBlock) ExecutionPayload() (*VersionedExecutionPayload, error) {
	versionedExecutionPayload := &VersionedExecutionPayload{
		Version: v.Version,
	}

	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("no execution payload in phase0")
	case DataVersionAltair:
		return nil, errors.New("no execution payload in altair")
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedExecutionPayload.Bellatrix = v.Bellatrix.Body.ExecutionPayload
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedExecutionPayload.Capella = v.Capella.Body.ExecutionPayload
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedExecutionPayload.Deneb = v.Deneb.Body.ExecutionPayload
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedExecutionPayload.Electra = v.Electra.Body.ExecutionPayload
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedExecutionPayload.Fulu = v.Fulu.Body.ExecutionPayload
	case DataVersionGloas:
		return nil, errors.New("no execution payload in gloas")
	case DataVersionHeze:
		return nil, errors.New("no execution payload in heze")
	case DataVersionIzar:
		return nil, errors.New("no execution payload in izar")
	case DataVersionPQ:
		return nil, errors.New("no execution payload in pq")
	default:
		return nil, errors.New("unknown version")
	}

	return versionedExecutionPayload, nil
}

// String returns a string version of the structure.
func (v *VersionedBeaconBlock) String() string {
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

// VRFReveal returns the VRF proof that takes the place of the RANDAO reveal.
func (v *VersionedBeaconBlock) VRFReveal() (izar.VRFProof, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.VRFProof{}, errors.New("vrf reveal not present before izar")
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Body == nil {
			return izar.VRFProof{}, errors.New("no izar block")
		}

		return v.Izar.Body.VRFReveal, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Body == nil {
			return izar.VRFProof{}, errors.New("no pq block")
		}

		return v.PQ.Body.VRFReveal, nil
	default:
		return izar.VRFProof{}, errors.New("unknown version")
	}
}
