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

// VersionedSignedBeaconBlock contains a versioned signed beacon block.
type VersionedSignedBeaconBlock struct {
	Version   DataVersion
	Phase0    *phase0.SignedBeaconBlock
	Altair    *altair.SignedBeaconBlock
	Bellatrix *bellatrix.SignedBeaconBlock
	Capella   *capella.SignedBeaconBlock
	Deneb     *deneb.SignedBeaconBlock
	Electra   *electra.SignedBeaconBlock
	Fulu      *electra.SignedBeaconBlock
	Gloas     *gloas.SignedBeaconBlock
	Heze      *heze.SignedBeaconBlock
	Izar      *izar.SignedBeaconBlock
	PQ        *pq.SignedBeaconBlock
}

// Slot returns the slot of the signed beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) Slot() (phase0.Slot, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil {
			return 0, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Slot, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil {
			return 0, errors.New("no altair block")
		}

		return v.Altair.Message.Slot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil {
			return 0, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Slot, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil {
			return 0, errors.New("no capella block")
		}

		return v.Capella.Message.Slot, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil {
			return 0, errors.New("no deneb block")
		}

		return v.Deneb.Message.Slot, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil {
			return 0, errors.New("no electra block")
		}

		return v.Electra.Message.Slot, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil {
			return 0, errors.New("no fulu block")
		}

		return v.Fulu.Message.Slot, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil {
			return 0, errors.New("no gloas block")
		}

		return v.Gloas.Message.Slot, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil {
			return 0, errors.New("no heze block")
		}

		return v.Heze.Message.Slot, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil {
			return 0, errors.New("no izar block")
		}

		return v.Izar.Message.Slot, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil {
			return 0, errors.New("no pq block")
		}

		return v.PQ.Message.Slot, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ProposerIndex returns the proposer index of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) ProposerIndex() (phase0.ValidatorIndex, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil {
			return 0, errors.New("no phase0 block")
		}

		return v.Phase0.Message.ProposerIndex, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil {
			return 0, errors.New("no altair block")
		}

		return v.Altair.Message.ProposerIndex, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil {
			return 0, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.ProposerIndex, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil {
			return 0, errors.New("no capella block")
		}

		return v.Capella.Message.ProposerIndex, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil {
			return 0, errors.New("no deneb block")
		}

		return v.Deneb.Message.ProposerIndex, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil {
			return 0, errors.New("no electra block")
		}

		return v.Electra.Message.ProposerIndex, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil {
			return 0, errors.New("no fulu block")
		}

		return v.Fulu.Message.ProposerIndex, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil {
			return 0, errors.New("no gloas block")
		}

		return v.Gloas.Message.ProposerIndex, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil {
			return 0, errors.New("no heze block")
		}

		return v.Heze.Message.ProposerIndex, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil {
			return 0, errors.New("no izar block")
		}

		return v.Izar.Message.ProposerIndex, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil {
			return 0, errors.New("no pq block")
		}

		return v.PQ.Message.ProposerIndex, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ExecutionBlockHash returns the block hash of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) ExecutionBlockHash() (phase0.Hash32, error) {
	switch v.Version {
	case DataVersionBellatrix:
		if v.Bellatrix == nil ||
			v.Bellatrix.Message == nil ||
			v.Bellatrix.Message.Body == nil ||
			v.Bellatrix.Message.Body.ExecutionPayload == nil {
			return phase0.Hash32{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.ExecutionPayload.BlockHash, nil
	case DataVersionCapella:
		if v.Capella == nil ||
			v.Capella.Message == nil ||
			v.Capella.Message.Body == nil ||
			v.Capella.Message.Body.ExecutionPayload == nil {
			return phase0.Hash32{}, errors.New("no capella block")
		}

		return v.Capella.Message.Body.ExecutionPayload.BlockHash, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil || v.Deneb.Message.Body.ExecutionPayload == nil {
			return phase0.Hash32{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.ExecutionPayload.BlockHash, nil
	case DataVersionElectra:
		if v.Electra == nil ||
			v.Electra.Message == nil ||
			v.Electra.Message.Body == nil ||
			v.Electra.Message.Body.ExecutionPayload == nil {
			return phase0.Hash32{}, errors.New("no electra block")
		}

		return v.Electra.Message.Body.ExecutionPayload.BlockHash, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil || v.Fulu.Message.Body.ExecutionPayload == nil {
			return phase0.Hash32{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.ExecutionPayload.BlockHash, nil
	case DataVersionGloas:
		if v.Gloas == nil ||
			v.Gloas.Message == nil ||
			v.Gloas.Message.Body == nil ||
			v.Gloas.Message.Body.SignedExecutionPayloadBid == nil ||
			v.Gloas.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return phase0.Hash32{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.SignedExecutionPayloadBid.Message.BlockHash, nil
	case DataVersionHeze:
		if v.Heze == nil ||
			v.Heze.Message == nil ||
			v.Heze.Message.Body == nil ||
			v.Heze.Message.Body.SignedExecutionPayloadBid == nil ||
			v.Heze.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return phase0.Hash32{}, errors.New("no heze block")
		}

		return v.Heze.Message.Body.SignedExecutionPayloadBid.Message.BlockHash, nil
	case DataVersionIzar:
		if v.Izar == nil ||
			v.Izar.Message == nil ||
			v.Izar.Message.Body == nil ||
			v.Izar.Message.Body.SignedExecutionPayloadBid == nil ||
			v.Izar.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return phase0.Hash32{}, errors.New("no izar block")
		}

		return v.Izar.Message.Body.SignedExecutionPayloadBid.Message.BlockHash, nil
	case DataVersionPQ:
		if v.PQ == nil ||
			v.PQ.Message == nil ||
			v.PQ.Message.Body == nil ||
			v.PQ.Message.Body.SignedExecutionPayloadBid == nil ||
			v.PQ.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return phase0.Hash32{}, errors.New("no pq block")
		}

		return v.PQ.Message.Body.SignedExecutionPayloadBid.Message.BlockHash, nil
	default:
		return phase0.Hash32{}, errors.New("unknown version")
	}
}

// ExecutionBlockNumber returns the block number of the beacon block.
func (v *VersionedSignedBeaconBlock) ExecutionBlockNumber() (uint64, error) {
	switch v.Version {
	case DataVersionBellatrix:
		if v.Bellatrix == nil ||
			v.Bellatrix.Message == nil ||
			v.Bellatrix.Message.Body == nil ||
			v.Bellatrix.Message.Body.ExecutionPayload == nil {
			return 0, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.ExecutionPayload.BlockNumber, nil
	case DataVersionCapella:
		if v.Capella == nil ||
			v.Capella.Message == nil ||
			v.Capella.Message.Body == nil ||
			v.Capella.Message.Body.ExecutionPayload == nil {
			return 0, errors.New("no capella block")
		}

		return v.Capella.Message.Body.ExecutionPayload.BlockNumber, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil || v.Deneb.Message.Body.ExecutionPayload == nil {
			return 0, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.ExecutionPayload.BlockNumber, nil
	case DataVersionElectra:
		if v.Electra == nil ||
			v.Electra.Message == nil ||
			v.Electra.Message.Body == nil ||
			v.Electra.Message.Body.ExecutionPayload == nil {
			return 0, errors.New("no electra block")
		}

		return v.Electra.Message.Body.ExecutionPayload.BlockNumber, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil || v.Fulu.Message.Body.ExecutionPayload == nil {
			return 0, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.ExecutionPayload.BlockNumber, nil
	case DataVersionGloas:
		return 0, errors.New("no execution block number for gloas block")
	case DataVersionHeze:
		return 0, errors.New("no execution block number for heze block")
	case DataVersionIzar:
		return 0, errors.New("no execution block number for izar block")
	case DataVersionPQ:
		return 0, errors.New("no execution block number for pq block")
	default:
		return 0, errors.New("unknown version")
	}
}

// ExecutionTransactions returns the execution payload transactions for the block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) ExecutionTransactions() ([]bellatrix.Transaction, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("phase0 block does not have execution transactions")
	case DataVersionAltair:
		return nil, errors.New("altair block does not have execution transactions")
	case DataVersionBellatrix:
		if v.Bellatrix == nil ||
			v.Bellatrix.Message == nil ||
			v.Bellatrix.Message.Body == nil ||
			v.Bellatrix.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.ExecutionPayload.Transactions, nil
	case DataVersionCapella:
		if v.Capella == nil ||
			v.Capella.Message == nil ||
			v.Capella.Message.Body == nil ||
			v.Capella.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.ExecutionPayload.Transactions, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil || v.Deneb.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.ExecutionPayload.Transactions, nil
	case DataVersionElectra:
		if v.Electra == nil ||
			v.Electra.Message == nil ||
			v.Electra.Message.Body == nil ||
			v.Electra.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.ExecutionPayload.Transactions, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil || v.Fulu.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.ExecutionPayload.Transactions, nil
	case DataVersionGloas:
		return nil, errors.New("no execution block transactions for gloas block")
	case DataVersionHeze:
		return nil, errors.New("no execution block transactions for heze block")
	case DataVersionIzar:
		return nil, errors.New("no execution block transactions for izar block")
	case DataVersionPQ:
		return nil, errors.New("no execution block transactions for pq block")
	default:
		return nil, errors.New("unknown version")
	}
}

// Graffiti returns the graffiti for the block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) Graffiti() ([32]byte, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return [32]byte{}, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Body.Graffiti, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return [32]byte{}, errors.New("no altair block")
		}

		return v.Altair.Message.Body.Graffiti, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return [32]byte{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.Graffiti, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return [32]byte{}, errors.New("no capella block")
		}

		return v.Capella.Message.Body.Graffiti, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return [32]byte{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.Graffiti, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return [32]byte{}, errors.New("no electra block")
		}

		return v.Electra.Message.Body.Graffiti, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return [32]byte{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.Graffiti, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return [32]byte{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.Graffiti, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return [32]byte{}, errors.New("no heze block")
		}

		return v.Heze.Message.Body.Graffiti, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return [32]byte{}, errors.New("no izar block")
		}

		return v.Izar.Message.Body.Graffiti, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return [32]byte{}, errors.New("no pq block")
		}

		return v.PQ.Message.Body.Graffiti, nil
	default:
		return [32]byte{}, errors.New("unknown version")
	}
}

// Attestations returns the attestations of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) Attestations() ([]*VersionedAttestation, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Phase0.Message.Body.Attestations))
		for i, attestation := range v.Phase0.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionPhase0,
				Phase0:  attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Altair.Message.Body.Attestations))
		for i, attestation := range v.Altair.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionAltair,
				Altair:  attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Bellatrix.Message.Body.Attestations))
		for i, attestation := range v.Bellatrix.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version:   DataVersionBellatrix,
				Bellatrix: attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Capella.Message.Body.Attestations))
		for i, attestation := range v.Capella.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionCapella,
				Capella: attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Deneb.Message.Body.Attestations))
		for i, attestation := range v.Deneb.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionDeneb,
				Deneb:   attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Electra.Message.Body.Attestations))
		for i, attestation := range v.Electra.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionElectra,
				Electra: attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Fulu.Message.Body.Attestations))
		for i, attestation := range v.Fulu.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionFulu,
				Fulu:    attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Gloas.Message.Body.Attestations))
		for i, attestation := range v.Gloas.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionGloas,
				Gloas:   attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Heze.Message.Body.Attestations))
		for i, attestation := range v.Heze.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionHeze,
				Heze:    attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.Izar.Message.Body.Attestations))
		for i, attestation := range v.Izar.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionIzar,
				Izar:    attestation,
			}
		}

		return versionedAttestations, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		versionedAttestations := make([]*VersionedAttestation, len(v.PQ.Message.Body.Attestations))
		for i, attestation := range v.PQ.Message.Body.Attestations {
			versionedAttestations[i] = &VersionedAttestation{
				Version: DataVersionPQ,
				PQ:      attestation,
			}
		}

		return versionedAttestations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Root returns the root of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) Root() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.Message.HashTreeRoot()
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.Message.HashTreeRoot()
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.HashTreeRoot()
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.Message.HashTreeRoot()
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.HashTreeRoot()
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.Message.HashTreeRoot()
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.HashTreeRoot()
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.HashTreeRoot()
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.Message.HashTreeRoot()
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.Message.HashTreeRoot()
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.Message.HashTreeRoot()
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// BodyRoot returns the body root of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) BodyRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Body.HashTreeRoot()
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.Message.Body.HashTreeRoot()
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.HashTreeRoot()
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.Message.Body.HashTreeRoot()
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.HashTreeRoot()
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.Message.Body.HashTreeRoot()
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.HashTreeRoot()
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.HashTreeRoot()
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.Message.Body.HashTreeRoot()
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.Message.Body.HashTreeRoot()
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.Message.Body.HashTreeRoot()
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// ParentRoot returns the parent root of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) ParentRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.Message.ParentRoot, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.Message.ParentRoot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.ParentRoot, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.Message.ParentRoot, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.ParentRoot, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.Message.ParentRoot, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.ParentRoot, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.ParentRoot, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.Message.ParentRoot, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.Message.ParentRoot, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.Message.ParentRoot, nil
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// StateRoot returns the state root of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) StateRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil {
			return phase0.Root{}, errors.New("no phase0 block")
		}

		return v.Phase0.Message.StateRoot, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil {
			return phase0.Root{}, errors.New("no altair block")
		}

		return v.Altair.Message.StateRoot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil {
			return phase0.Root{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.StateRoot, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil {
			return phase0.Root{}, errors.New("no capella block")
		}

		return v.Capella.Message.StateRoot, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil {
			return phase0.Root{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.StateRoot, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil {
			return phase0.Root{}, errors.New("no electra block")
		}

		return v.Electra.Message.StateRoot, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil {
			return phase0.Root{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.StateRoot, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil {
			return phase0.Root{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.StateRoot, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil {
			return phase0.Root{}, errors.New("no heze block")
		}

		return v.Heze.Message.StateRoot, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil {
			return phase0.Root{}, errors.New("no izar block")
		}

		return v.Izar.Message.StateRoot, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil {
			return phase0.Root{}, errors.New("no pq block")
		}

		return v.PQ.Message.StateRoot, nil
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// RandaoReveal returns the randao reveal of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) RandaoReveal() (phase0.BLSSignature, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Body.RANDAOReveal, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no altair block")
		}

		return v.Altair.Message.Body.RANDAOReveal, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.RANDAOReveal, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no capella block")
		}

		return v.Capella.Message.Body.RANDAOReveal, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.RANDAOReveal, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no electra block")
		}

		return v.Electra.Message.Body.RANDAOReveal, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.RANDAOReveal, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.RANDAOReveal, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no heze block")
		}

		return v.Heze.Message.Body.RANDAOReveal, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no izar block")
		}

		return phase0.BLSSignature{}, errors.New("izar blocks carry a VRF proof as RANDAO reveal")
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return phase0.BLSSignature{}, errors.New("no pq block")
		}

		return phase0.BLSSignature{}, errors.New("pq blocks carry a VRF proof as RANDAO reveal")
	default:
		return phase0.BLSSignature{}, errors.New("unknown version")
	}
}

// ETH1Data returns the eth1 data of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) ETH1Data() (*phase0.ETH1Data, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Body.ETH1Data, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		return v.Altair.Message.Body.ETH1Data, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.ETH1Data, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.ETH1Data, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.ETH1Data, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.ETH1Data, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.ETH1Data, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.ETH1Data, nil
	case DataVersionHeze:
		return nil, errors.New("no eth1 data in heze")
	case DataVersionIzar:
		return nil, errors.New("no eth1 data in izar")
	case DataVersionPQ:
		return nil, errors.New("no eth1 data in pq")
	default:
		return nil, errors.New("unknown version")
	}
}

// Deposits returns the deposits of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) Deposits() ([]*phase0.Deposit, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Body.Deposits, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		return v.Altair.Message.Body.Deposits, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.Deposits, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.Deposits, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.Deposits, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.Deposits, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.Deposits, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.Deposits, nil
	case DataVersionHeze:
		return nil, errors.New("no deposits in heze")
	case DataVersionIzar:
		return nil, errors.New("no deposits in izar")
	case DataVersionPQ:
		return nil, errors.New("no deposits in pq")
	default:
		return nil, errors.New("unknown version")
	}
}

// VoluntaryExits returns the voluntary exits of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) VoluntaryExits() ([]*phase0.SignedVoluntaryExit, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		return v.Phase0.Message.Body.VoluntaryExits, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		return v.Altair.Message.Body.VoluntaryExits, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.VoluntaryExits, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.VoluntaryExits, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.VoluntaryExits, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.VoluntaryExits, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.VoluntaryExits, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.VoluntaryExits, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		return v.Heze.Message.Body.VoluntaryExits, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		return []*phase0.SignedVoluntaryExit{}, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		return []*phase0.SignedVoluntaryExit{}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// AttesterSlashings returns the attester slashings of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) AttesterSlashings() ([]VersionedAttesterSlashing, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Phase0.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Phase0.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionPhase0,
				Phase0:  attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Altair.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Altair.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionAltair,
				Altair:  attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Bellatrix.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Bellatrix.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version:   DataVersionBellatrix,
				Bellatrix: attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Capella.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Capella.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionCapella,
				Capella: attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Deneb.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Deneb.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionDeneb,
				Deneb:   attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Electra.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Electra.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionElectra,
				Electra: attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Fulu.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Fulu.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionFulu,
				Fulu:    attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Gloas.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Gloas.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionGloas,
				Gloas:   attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Heze.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Heze.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionHeze,
				Heze:    attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.Izar.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.Izar.Message.Body.AttesterSlashings {
			versionedAttesterSlashings[i] = VersionedAttesterSlashing{
				Version: DataVersionIzar,
				Izar:    attesterSlashing,
			}
		}

		return versionedAttesterSlashings, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		versionedAttesterSlashings := make([]VersionedAttesterSlashing, len(v.PQ.Message.Body.AttesterSlashings))
		for i, attesterSlashing := range v.PQ.Message.Body.AttesterSlashings {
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
func (v *VersionedSignedBeaconBlock) ProposerSlashings() ([]VersionedProposerSlashing, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil || v.Phase0.Message == nil || v.Phase0.Message.Body == nil {
			return nil, errors.New("no phase0 block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Phase0.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Phase0.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionPhase0,
				Phase0:  proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Altair.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Altair.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionAltair,
				Altair:  proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Bellatrix.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Bellatrix.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version:   DataVersionBellatrix,
				Bellatrix: proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Capella.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Capella.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionCapella,
				Capella: proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Deneb.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Deneb.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionDeneb,
				Deneb:   proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Electra.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Electra.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionElectra,
				Electra: proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Fulu.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Fulu.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionFulu,
				Fulu:    proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Gloas.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Gloas.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionGloas,
				Gloas:   proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Heze.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Heze.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionHeze,
				Heze:    proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.Izar.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.Izar.Message.Body.ProposerSlashings {
			versionedProposerSlashings[i] = VersionedProposerSlashing{
				Version: DataVersionIzar,
				Izar:    proposerSlashing,
			}
		}

		return versionedProposerSlashings, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		versionedProposerSlashings := make([]VersionedProposerSlashing, len(v.PQ.Message.Body.ProposerSlashings))
		for i, proposerSlashing := range v.PQ.Message.Body.ProposerSlashings {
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

// SyncAggregate returns the sync aggregate of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) SyncAggregate() (*altair.SyncAggregate, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("phase0 block does not have sync aggregate")
	case DataVersionAltair:
		if v.Altair == nil || v.Altair.Message == nil || v.Altair.Message.Body == nil {
			return nil, errors.New("no altair block")
		}

		return v.Altair.Message.Body.SyncAggregate, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		return v.Bellatrix.Message.Body.SyncAggregate, nil
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.SyncAggregate, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.SyncAggregate, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.SyncAggregate, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.SyncAggregate, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.SyncAggregate, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		return v.Heze.Message.Body.SyncAggregate, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		return nil, errors.New("izar blocks carry no sync aggregate")
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		return nil, errors.New("pq blocks carry no sync aggregate")
	default:
		return nil, errors.New("unknown version")
	}
}

// BLSToExecutionChanges returns the bls to execution changes of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) BLSToExecutionChanges() ([]*capella.SignedBLSToExecutionChange, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("phase0 block does not have bls to execution changes")
	case DataVersionAltair:
		return nil, errors.New("altair block does not have bls to execution changes")
	case DataVersionBellatrix:
		return nil, errors.New("bellatrix block does not have bls to execution changes")
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.BLSToExecutionChanges, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.BLSToExecutionChanges, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.BLSToExecutionChanges, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.BLSToExecutionChanges, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.BLSToExecutionChanges, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		return v.Heze.Message.Body.BLSToExecutionChanges, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		return []*capella.SignedBLSToExecutionChange{}, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		return []*capella.SignedBLSToExecutionChange{}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Withdrawals returns the withdrawals of the beacon block.
func (v *VersionedSignedBeaconBlock) Withdrawals() ([]*capella.Withdrawal, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("phase0 block does not have execution withdrawals")
	case DataVersionAltair:
		return nil, errors.New("altair block does not have execution withdrawals")
	case DataVersionBellatrix:
		return nil, errors.New("bellatrix block does not have execution withdrawals")
	case DataVersionCapella:
		if v.Capella == nil ||
			v.Capella.Message == nil ||
			v.Capella.Message.Body == nil ||
			v.Capella.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no capella block")
		}

		return v.Capella.Message.Body.ExecutionPayload.Withdrawals, nil
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil || v.Deneb.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.ExecutionPayload.Withdrawals, nil
	case DataVersionElectra:
		if v.Electra == nil ||
			v.Electra.Message == nil ||
			v.Electra.Message.Body == nil ||
			v.Electra.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.ExecutionPayload.Withdrawals, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil || v.Fulu.Message.Body.ExecutionPayload == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.ExecutionPayload.Withdrawals, nil
	case DataVersionGloas:
		return nil, errors.New("no execution payload withdrawals for gloas block")
	case DataVersionHeze:
		return nil, errors.New("no execution payload withdrawals for heze block")
	case DataVersionIzar:
		return nil, errors.New("no execution payload withdrawals for izar block")
	case DataVersionPQ:
		return nil, errors.New("no execution payload withdrawals for pq block")
	default:
		return nil, errors.New("unknown version")
	}
}

// BlobKZGCommitments returns the blob KZG commitments of the beacon block.
//
//nolint:gocyclo
func (v *VersionedSignedBeaconBlock) BlobKZGCommitments() ([]deneb.KZGCommitment, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("phase0 block does not have kzg commitments")
	case DataVersionAltair:
		return nil, errors.New("altair block does not have kzg commitments")
	case DataVersionBellatrix:
		return nil, errors.New("bellatrix block does not have kzg commitments")
	case DataVersionCapella:
		return nil, errors.New("capella block does not have kzg commitments")
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		return v.Deneb.Message.Body.BlobKZGCommitments, nil
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.BlobKZGCommitments, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.BlobKZGCommitments, nil
	case DataVersionGloas:
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil ||
			v.Gloas.Message.Body.SignedExecutionPayloadBid == nil ||
			v.Gloas.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return nil, errors.New("no gloas block")
		}

		return v.Gloas.Message.Body.SignedExecutionPayloadBid.Message.BlobKZGCommitments, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil ||
			v.Heze.Message.Body.SignedExecutionPayloadBid == nil ||
			v.Heze.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return nil, errors.New("no heze block")
		}

		return v.Heze.Message.Body.SignedExecutionPayloadBid.Message.BlobKZGCommitments, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil ||
			v.Izar.Message.Body.SignedExecutionPayloadBid == nil ||
			v.Izar.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return nil, errors.New("no izar block")
		}

		return v.Izar.Message.Body.SignedExecutionPayloadBid.Message.BlobKZGCommitments, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil ||
			v.PQ.Message.Body.SignedExecutionPayloadBid == nil ||
			v.PQ.Message.Body.SignedExecutionPayloadBid.Message == nil {
			return nil, errors.New("no pq block")
		}

		return v.PQ.Message.Body.SignedExecutionPayloadBid.Message.BlobKZGCommitments, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ExecutionRequests returs the execution requests for the block.
func (v *VersionedSignedBeaconBlock) ExecutionRequests() (*electra.ExecutionRequests, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("phase0 block does not have execution requests")
	case DataVersionAltair:
		return nil, errors.New("altair block does not have execution requests")
	case DataVersionBellatrix:
		return nil, errors.New("bellatrix block does not have execution requests")
	case DataVersionCapella:
		return nil, errors.New("capella block does not have execution requests")
	case DataVersionDeneb:
		return nil, errors.New("deneb block does not have execution requests")
	case DataVersionElectra:
		if v.Electra == nil ||
			v.Electra.Message == nil ||
			v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		return v.Electra.Message.Body.ExecutionRequests, nil
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		return v.Fulu.Message.Body.ExecutionRequests, nil
	case DataVersionGloas:
		return nil, errors.New("gloas block does not have execution requests")
	case DataVersionHeze:
		return nil, errors.New("heze block does not have execution requests")
	case DataVersionIzar:
		return nil, errors.New("no execution requests for izar block")
	case DataVersionPQ:
		return nil, errors.New("no execution requests for pq block")
	default:
		return nil, errors.New("unknown version")
	}
}

// ExecutionPayload returns the execution payload of the signed beacon block.
func (v *VersionedSignedBeaconBlock) ExecutionPayload() (*VersionedExecutionPayload, error) {
	versionedExecutionPayload := &VersionedExecutionPayload{
		Version: v.Version,
	}

	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("no execution payload in phase0")
	case DataVersionAltair:
		return nil, errors.New("no execution payload in altair")
	case DataVersionBellatrix:
		if v.Bellatrix == nil || v.Bellatrix.Message == nil || v.Bellatrix.Message.Body == nil {
			return nil, errors.New("no bellatrix block")
		}

		versionedExecutionPayload.Bellatrix = v.Bellatrix.Message.Body.ExecutionPayload
	case DataVersionCapella:
		if v.Capella == nil || v.Capella.Message == nil || v.Capella.Message.Body == nil {
			return nil, errors.New("no capella block")
		}

		versionedExecutionPayload.Capella = v.Capella.Message.Body.ExecutionPayload
	case DataVersionDeneb:
		if v.Deneb == nil || v.Deneb.Message == nil || v.Deneb.Message.Body == nil {
			return nil, errors.New("no deneb block")
		}

		versionedExecutionPayload.Deneb = v.Deneb.Message.Body.ExecutionPayload
	case DataVersionElectra:
		if v.Electra == nil || v.Electra.Message == nil || v.Electra.Message.Body == nil {
			return nil, errors.New("no electra block")
		}

		versionedExecutionPayload.Electra = v.Electra.Message.Body.ExecutionPayload
	case DataVersionFulu:
		if v.Fulu == nil || v.Fulu.Message == nil || v.Fulu.Message.Body == nil {
			return nil, errors.New("no fulu block")
		}

		versionedExecutionPayload.Fulu = v.Fulu.Message.Body.ExecutionPayload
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
func (v *VersionedSignedBeaconBlock) String() string {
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

// SignedExecutionPayloadBid returns the execution payload bid of the beacon block.
func (v *VersionedSignedBeaconBlock) SignedExecutionPayloadBid() (*VersionedSignedExecutionPayloadBid, error) {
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
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.Message.Body.SignedExecutionPayloadBid,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionHeze,
			Heze:    v.Heze.Message.Body.SignedExecutionPayloadBid,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionIzar,
			Izar:    v.Izar.Message.Body.SignedExecutionPayloadBid,
		}, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		return &VersionedSignedExecutionPayloadBid{
			Version: DataVersionPQ,
			PQ:      v.PQ.Message.Body.SignedExecutionPayloadBid,
		}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ParentExecutionRequests returns the execution requests of the parent payload carried by the beacon block.
func (v *VersionedSignedBeaconBlock) ParentExecutionRequests() (*VersionedExecutionRequests, error) {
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
		if v.Gloas == nil || v.Gloas.Message == nil || v.Gloas.Message.Body == nil {
			return nil, errors.New("no gloas block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.Message.Body.ParentExecutionRequests,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil || v.Heze.Message == nil || v.Heze.Message.Body == nil {
			return nil, errors.New("no heze block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionHeze,
			Heze:    v.Heze.Message.Body.ParentExecutionRequests,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return nil, errors.New("no izar block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionIzar,
			Izar:    v.Izar.Message.Body.ParentExecutionRequests,
		}, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return nil, errors.New("no pq block")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionPQ,
			PQ:      v.PQ.Message.Body.ParentExecutionRequests,
		}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// IsEmpty returns true if there is no block.
func (v *VersionedSignedBeaconBlock) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil && v.Capella == nil && v.Deneb == nil &&
		v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// VRFReveal returns the VRF proof that takes the place of the RANDAO reveal.
func (v *VersionedSignedBeaconBlock) VRFReveal() (izar.VRFProof, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.VRFProof{}, errors.New("vrf reveal not present before izar")
	case DataVersionIzar:
		if v.Izar == nil || v.Izar.Message == nil || v.Izar.Message.Body == nil {
			return izar.VRFProof{}, errors.New("no izar block")
		}

		return v.Izar.Message.Body.VRFReveal, nil
	case DataVersionPQ:
		if v.PQ == nil || v.PQ.Message == nil || v.PQ.Message.Body == nil {
			return izar.VRFProof{}, errors.New("no pq block")
		}

		return v.PQ.Message.Body.VRFReveal, nil
	default:
		return izar.VRFProof{}, errors.New("unknown version")
	}
}

// XMSSSignature returns the XMSS signature of the beacon block.
func (v *VersionedSignedBeaconBlock) XMSSSignature() (izar.XMSSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.XMSSSignature{}, errors.New("xmss signature not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return izar.XMSSSignature{}, errors.New("no izar block")
		}

		return v.Izar.Signature, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return izar.XMSSSignature{}, errors.New("no pq block")
		}

		return v.PQ.Signature, nil
	default:
		return izar.XMSSSignature{}, errors.New("unknown version")
	}
}
