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

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

// VersionedExecutionRequests contains versioned execution layer triggered
// requests. The container is introduced in Electra; builder requests are added
// in Gloas (EIP-8282).
type VersionedExecutionRequests struct {
	Version DataVersion
	Electra *electra.ExecutionRequests
	Fulu    *electra.ExecutionRequests
	Gloas   *gloas.ExecutionRequests
	Heze    *heze.ExecutionRequests
	Izar    *izar.ExecutionRequests
	PQ      *izar.ExecutionRequests
}

// IsEmpty returns true if no fork-specific execution requests are populated.
func (v *VersionedExecutionRequests) IsEmpty() bool {
	return v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// Deposits returns the deposit requests.
func (v *VersionedExecutionRequests) Deposits() ([]*electra.DepositRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return nil, errors.New("execution requests are not present before electra")
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra execution requests")
		}

		return v.Electra.Deposits, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu execution requests")
		}

		return v.Fulu.Deposits, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution requests")
		}

		return v.Gloas.Deposits, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.Deposits, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.Deposits, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.Deposits, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Withdrawals returns the withdrawal requests.
func (v *VersionedExecutionRequests) Withdrawals() ([]*electra.WithdrawalRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return nil, errors.New("execution requests are not present before electra")
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra execution requests")
		}

		return v.Electra.Withdrawals, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu execution requests")
		}

		return v.Fulu.Withdrawals, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution requests")
		}

		return v.Gloas.Withdrawals, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.Withdrawals, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.Withdrawals, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.Withdrawals, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Consolidations returns the consolidation requests.
func (v *VersionedExecutionRequests) Consolidations() ([]*electra.ConsolidationRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return nil, errors.New("execution requests are not present before electra")
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra execution requests")
		}

		return v.Electra.Consolidations, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu execution requests")
		}

		return v.Fulu.Consolidations, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution requests")
		}

		return v.Gloas.Consolidations, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.Consolidations, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.Consolidations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.Consolidations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderDeposits returns the builder deposit requests (EIP-8282, gloas onwards).
func (v *VersionedExecutionRequests) BuilderDeposits() ([]*gloas.BuilderDepositRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu:
		return nil, errors.New("builder deposit requests are not present before gloas")
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution requests")
		}

		return v.Gloas.BuilderDeposits, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.BuilderDeposits, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.BuilderDeposits, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.BuilderDeposits, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderExits returns the builder exit requests (EIP-8282, gloas onwards).
func (v *VersionedExecutionRequests) BuilderExits() ([]*gloas.BuilderExitRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu:
		return nil, errors.New("builder exit requests are not present before gloas")
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution requests")
		}

		return v.Gloas.BuilderExits, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.BuilderExits, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.BuilderExits, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.BuilderExits, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// String returns a string version of the structure.
func (v *VersionedExecutionRequests) String() string {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return ""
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

// ValidatorPreregistrations returns the validator preregistration requests.
func (v *VersionedExecutionRequests) ValidatorPreregistrations() ([]*izar.ValidatorPreregistrationRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return nil, errors.New("validator preregistration requests not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.ValidatorPreregistrations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.ValidatorPreregistrations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderPreregistrations returns the builder preregistration requests.
func (v *VersionedExecutionRequests) BuilderPreregistrations() ([]*izar.BuilderPreregistrationRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return nil, errors.New("builder preregistration requests not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.BuilderPreregistrations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.BuilderPreregistrations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// VoluntaryExits returns the voluntary exit requests.
func (v *VersionedExecutionRequests) VoluntaryExits() ([]*izar.VoluntaryExitRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return nil, errors.New("voluntary exit requests not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.VoluntaryExits, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.VoluntaryExits, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// SweepThresholds returns the set sweep threshold requests.
func (v *VersionedExecutionRequests) SweepThresholds() ([]*izar.SetSweepThresholdRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return nil, errors.New("set sweep threshold requests not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.SweepThresholds, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.SweepThresholds, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ValidatorPQRegistrations returns the validator PQ registration requests (EIP-8483, heze onwards).
func (v *VersionedExecutionRequests) ValidatorPQRegistrations() ([]*heze.ValidatorPQRegistrationRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas:
		return nil, errors.New("validator pq registration requests are not present before heze")
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.ValidatorPQRegistrations, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.ValidatorPQRegistrations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.ValidatorPQRegistrations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderPQRegistrations returns the builder PQ registration requests (EIP-8483, heze onwards).
func (v *VersionedExecutionRequests) BuilderPQRegistrations() ([]*heze.BuilderPQRegistrationRequest, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas:
		return nil, errors.New("builder pq registration requests are not present before heze")
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution requests")
		}

		return v.Heze.BuilderPQRegistrations, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution requests")
		}

		return v.Izar.BuilderPQRegistrations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution requests")
		}

		return v.PQ.BuilderPQRegistrations, nil
	default:
		return nil, errors.New("unknown version")
	}
}
