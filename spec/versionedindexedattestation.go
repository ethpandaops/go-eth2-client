// Copyright © 2024 - 2026 Attestant Limited.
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

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// VersionedIndexedAttestation contains a versioned indexed attestation.
type VersionedIndexedAttestation struct {
	Version   DataVersion
	Phase0    *phase0.IndexedAttestation
	Altair    *phase0.IndexedAttestation
	Bellatrix *phase0.IndexedAttestation
	Capella   *phase0.IndexedAttestation
	Deneb     *phase0.IndexedAttestation
	Electra   *electra.IndexedAttestation
	Fulu      *electra.IndexedAttestation
	Gloas     *gloas.IndexedAttestation
	Heze      *gloas.IndexedAttestation
	Izar      *izar.IndexedAttestation
	PQ        *pq.IndexedAttestation
}

// IsEmpty returns true if there is no block.
func (v *VersionedIndexedAttestation) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil &&
		v.Capella == nil && v.Deneb == nil && v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil &&
		v.Izar == nil && v.PQ == nil
}

// AttestingIndices returns the attesting indices of the indexed attestation.
func (v *VersionedIndexedAttestation) AttestingIndices() ([]uint64, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no Phase0 indexed attestation")
		}

		return v.Phase0.AttestingIndices, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no Altair indexed attestation")
		}

		return v.Altair.AttestingIndices, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no Bellatrix indexed attestation")
		}

		return v.Bellatrix.AttestingIndices, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no Capella indexed attestation")
		}

		return v.Capella.AttestingIndices, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no Deneb indexed attestation")
		}

		return v.Deneb.AttestingIndices, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra indexed attestation")
		}

		return v.Electra.AttestingIndices, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu indexed attestation")
		}

		return v.Fulu.AttestingIndices, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas indexed attestation")
		}

		return v.Gloas.AttestingIndices, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze indexed attestation")
		}

		return v.Heze.AttestingIndices, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar indexed attestation")
		}

		return v.Izar.AttestingIndices, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq indexed attestation")
		}

		return v.PQ.AttestingIndices, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Data returns the data of the indexed attestation.
func (v *VersionedIndexedAttestation) Data() (*phase0.AttestationData, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no Phase0 indexed attestation")
		}

		return v.Phase0.Data, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no Altair indexed attestation")
		}

		return v.Altair.Data, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no Bellatrix indexed attestation")
		}

		return v.Bellatrix.Data, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no Capella indexed attestation")
		}

		return v.Capella.Data, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no Deneb indexed attestation")
		}

		return v.Deneb.Data, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra indexed attestation")
		}

		return v.Electra.Data, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu indexed attestation")
		}

		return v.Fulu.Data, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas indexed attestation")
		}

		return v.Gloas.Data, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze indexed attestation")
		}

		return v.Heze.Data, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar indexed attestation")
		}

		return v.Izar.Data, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq indexed attestation")
		}

		return v.PQ.Data, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Signature returns the signature of the indexed attestation.
func (v *VersionedIndexedAttestation) Signature() (phase0.BLSSignature, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.BLSSignature{}, errors.New("no Phase0 indexed attestation")
		}

		return v.Phase0.Signature, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.BLSSignature{}, errors.New("no Altair indexed attestation")
		}

		return v.Altair.Signature, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.BLSSignature{}, errors.New("no Bellatrix indexed attestation")
		}

		return v.Bellatrix.Signature, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.BLSSignature{}, errors.New("no Capella indexed attestation")
		}

		return v.Capella.Signature, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.BLSSignature{}, errors.New("no Deneb indexed attestation")
		}

		return v.Deneb.Signature, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.BLSSignature{}, errors.New("no Electra indexed attestation")
		}

		return v.Electra.Signature, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.BLSSignature{}, errors.New("no Fulu indexed attestation")
		}

		return v.Fulu.Signature, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.BLSSignature{}, errors.New("no Gloas indexed attestation")
		}

		return v.Gloas.Signature, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.BLSSignature{}, errors.New("no Heze indexed attestation")
		}

		return v.Heze.Signature, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.BLSSignature{}, errors.New("no izar indexed attestation")
		}

		return phase0.BLSSignature{}, errors.New("izar indexed attestations carry no signature")
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.BLSSignature{}, errors.New("no pq indexed attestation")
		}

		return phase0.BLSSignature{}, errors.New("pq indexed attestations carry XMSS signatures")
	default:
		return phase0.BLSSignature{}, errors.New("unknown version")
	}
}

// String returns a string version of the structure.
func (v *VersionedIndexedAttestation) String() string {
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

// XMSSSignatures returns the XMSS signatures of the indexed attestation, one per attesting index.
func (v *VersionedIndexedAttestation) XMSSSignatures() ([]izar.XMSSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze, DataVersionIzar:
		return nil, errors.New("xmss signatures not present before pq")
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq indexed attestation")
		}

		return v.PQ.Signatures, nil
	default:
		return nil, errors.New("unknown version")
	}
}
