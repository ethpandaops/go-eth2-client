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

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedValidator contains a versioned validator.
type VersionedValidator struct {
	Version   DataVersion
	Phase0    *phase0.Validator
	Altair    *phase0.Validator
	Bellatrix *phase0.Validator
	Capella   *phase0.Validator
	Deneb     *phase0.Validator
	Electra   *phase0.Validator
	Fulu      *phase0.Validator
	Gloas     *phase0.Validator
	Heze      *phase0.Validator
	Izar      *izar.Validator
	PQ        *izar.Validator
}

// IsEmpty returns true if no fork-specific validator is populated.
func (v *VersionedValidator) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil && v.Capella == nil && v.Deneb == nil &&
		v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedValidator) String() string {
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

// PublicKey returns the public key of the validator.
func (v *VersionedValidator) PublicKey() (*VersionedPubKey, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 validator")
		}

		return &VersionedPubKey{Version: DataVersionPhase0, BLS: &v.Phase0.PublicKey}, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair validator")
		}

		return &VersionedPubKey{Version: DataVersionAltair, BLS: &v.Altair.PublicKey}, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix validator")
		}

		return &VersionedPubKey{Version: DataVersionBellatrix, BLS: &v.Bellatrix.PublicKey}, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella validator")
		}

		return &VersionedPubKey{Version: DataVersionCapella, BLS: &v.Capella.PublicKey}, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb validator")
		}

		return &VersionedPubKey{Version: DataVersionDeneb, BLS: &v.Deneb.PublicKey}, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra validator")
		}

		return &VersionedPubKey{Version: DataVersionElectra, BLS: &v.Electra.PublicKey}, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu validator")
		}

		return &VersionedPubKey{Version: DataVersionFulu, BLS: &v.Fulu.PublicKey}, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas validator")
		}

		return &VersionedPubKey{Version: DataVersionGloas, BLS: &v.Gloas.PublicKey}, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze validator")
		}

		return &VersionedPubKey{Version: DataVersionHeze, BLS: &v.Heze.PublicKey}, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar validator")
		}

		return &VersionedPubKey{Version: DataVersionIzar, XMSS: &v.Izar.PublicKey}, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq validator")
		}

		return &VersionedPubKey{Version: DataVersionPQ, XMSS: &v.PQ.PublicKey}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// VRFRoot returns the VRF root of the validator.
func (v *VersionedValidator) VRFRoot() (izar.VRFRoot, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.VRFRoot{}, fmt.Errorf("no vrf root in %s", v.Version)
	case DataVersionIzar:
		if v.Izar == nil {
			return izar.VRFRoot{}, errors.New("no izar validator")
		}

		return v.Izar.VRFRoot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return izar.VRFRoot{}, errors.New("no pq validator")
		}

		return v.PQ.VRFRoot, nil
	default:
		return izar.VRFRoot{}, errors.New("unknown version")
	}
}

// ValidatorVersion returns the version of the validator record.
func (v *VersionedValidator) ValidatorVersion() (uint8, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return 0, fmt.Errorf("no validator version in %s", v.Version)
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.ValidatorVersion, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.ValidatorVersion, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ExecutionAddress returns the execution address of the validator.
func (v *VersionedValidator) ExecutionAddress() (bellatrix.ExecutionAddress, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return bellatrix.ExecutionAddress{}, fmt.Errorf("no execution address in %s", v.Version)
	case DataVersionIzar:
		if v.Izar == nil {
			return bellatrix.ExecutionAddress{}, errors.New("no izar validator")
		}

		return v.Izar.ExecutionAddress, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return bellatrix.ExecutionAddress{}, errors.New("no pq validator")
		}

		return v.PQ.ExecutionAddress, nil
	default:
		return bellatrix.ExecutionAddress{}, errors.New("unknown version")
	}
}

// MaxEffectiveBalance returns the maximum effective balance of the validator.
func (v *VersionedValidator) MaxEffectiveBalance() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return 0, fmt.Errorf("no max effective balance in %s", v.Version)
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.MaxEffectiveBalance, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.MaxEffectiveBalance, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// WithdrawalCredentials returns the withdrawal credentials of the validator.
func (v *VersionedValidator) WithdrawalCredentials() ([]byte, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 validator")
		}

		return v.Phase0.WithdrawalCredentials, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair validator")
		}

		return v.Altair.WithdrawalCredentials, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.WithdrawalCredentials, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella validator")
		}

		return v.Capella.WithdrawalCredentials, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb validator")
		}

		return v.Deneb.WithdrawalCredentials, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra validator")
		}

		return v.Electra.WithdrawalCredentials, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu validator")
		}

		return v.Fulu.WithdrawalCredentials, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas validator")
		}

		return v.Gloas.WithdrawalCredentials, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze validator")
		}

		return v.Heze.WithdrawalCredentials, nil
	case DataVersionIzar:
		// The Izar record has no withdrawal credentials: an execution address and a
		// maximum effective balance replace them.
		return nil, errors.New("izar validator has no withdrawal credentials")
	case DataVersionPQ:
		// The Izar record has no withdrawal credentials: an execution address and a
		// maximum effective balance replace them.
		return nil, errors.New("pq validator has no withdrawal credentials")
	default:
		return nil, errors.New("unknown version")
	}
}

// EffectiveBalance returns the effective balance of the validator.
func (v *VersionedValidator) EffectiveBalance() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 validator")
		}

		return v.Phase0.EffectiveBalance, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair validator")
		}

		return v.Altair.EffectiveBalance, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.EffectiveBalance, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella validator")
		}

		return v.Capella.EffectiveBalance, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb validator")
		}

		return v.Deneb.EffectiveBalance, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra validator")
		}

		return v.Electra.EffectiveBalance, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu validator")
		}

		return v.Fulu.EffectiveBalance, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas validator")
		}

		return v.Gloas.EffectiveBalance, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze validator")
		}

		return v.Heze.EffectiveBalance, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.EffectiveBalance, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.EffectiveBalance, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// Slashed returns whether the validator is slashed.
func (v *VersionedValidator) Slashed() (bool, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return false, errors.New("no phase0 validator")
		}

		return v.Phase0.Slashed, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return false, errors.New("no altair validator")
		}

		return v.Altair.Slashed, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return false, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.Slashed, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return false, errors.New("no capella validator")
		}

		return v.Capella.Slashed, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return false, errors.New("no deneb validator")
		}

		return v.Deneb.Slashed, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return false, errors.New("no electra validator")
		}

		return v.Electra.Slashed, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return false, errors.New("no fulu validator")
		}

		return v.Fulu.Slashed, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return false, errors.New("no gloas validator")
		}

		return v.Gloas.Slashed, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return false, errors.New("no heze validator")
		}

		return v.Heze.Slashed, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return false, errors.New("no izar validator")
		}

		return v.Izar.Slashed, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return false, errors.New("no pq validator")
		}

		return v.PQ.Slashed, nil
	default:
		return false, errors.New("unknown version")
	}
}

// ActivationEligibilityEpoch returns the epoch at which the validator became eligible for activation.
func (v *VersionedValidator) ActivationEligibilityEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 validator")
		}

		return v.Phase0.ActivationEligibilityEpoch, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair validator")
		}

		return v.Altair.ActivationEligibilityEpoch, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.ActivationEligibilityEpoch, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella validator")
		}

		return v.Capella.ActivationEligibilityEpoch, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb validator")
		}

		return v.Deneb.ActivationEligibilityEpoch, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra validator")
		}

		return v.Electra.ActivationEligibilityEpoch, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu validator")
		}

		return v.Fulu.ActivationEligibilityEpoch, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas validator")
		}

		return v.Gloas.ActivationEligibilityEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze validator")
		}

		return v.Heze.ActivationEligibilityEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.ActivationEligibilityEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.ActivationEligibilityEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ActivationEpoch returns the activation epoch of the validator.
func (v *VersionedValidator) ActivationEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 validator")
		}

		return v.Phase0.ActivationEpoch, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair validator")
		}

		return v.Altair.ActivationEpoch, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.ActivationEpoch, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella validator")
		}

		return v.Capella.ActivationEpoch, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb validator")
		}

		return v.Deneb.ActivationEpoch, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra validator")
		}

		return v.Electra.ActivationEpoch, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu validator")
		}

		return v.Fulu.ActivationEpoch, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas validator")
		}

		return v.Gloas.ActivationEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze validator")
		}

		return v.Heze.ActivationEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.ActivationEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.ActivationEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ExitEpoch returns the exit epoch of the validator.
func (v *VersionedValidator) ExitEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 validator")
		}

		return v.Phase0.ExitEpoch, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair validator")
		}

		return v.Altair.ExitEpoch, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.ExitEpoch, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella validator")
		}

		return v.Capella.ExitEpoch, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb validator")
		}

		return v.Deneb.ExitEpoch, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra validator")
		}

		return v.Electra.ExitEpoch, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu validator")
		}

		return v.Fulu.ExitEpoch, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas validator")
		}

		return v.Gloas.ExitEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze validator")
		}

		return v.Heze.ExitEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.ExitEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.ExitEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// WithdrawableEpoch returns the epoch at which the validator can withdraw.
func (v *VersionedValidator) WithdrawableEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no phase0 validator")
		}

		return v.Phase0.WithdrawableEpoch, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no altair validator")
		}

		return v.Altair.WithdrawableEpoch, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no bellatrix validator")
		}

		return v.Bellatrix.WithdrawableEpoch, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no capella validator")
		}

		return v.Capella.WithdrawableEpoch, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no deneb validator")
		}

		return v.Deneb.WithdrawableEpoch, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra validator")
		}

		return v.Electra.WithdrawableEpoch, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu validator")
		}

		return v.Fulu.WithdrawableEpoch, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas validator")
		}

		return v.Gloas.WithdrawableEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze validator")
		}

		return v.Heze.WithdrawableEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar validator")
		}

		return v.Izar.WithdrawableEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq validator")
		}

		return v.PQ.WithdrawableEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}
