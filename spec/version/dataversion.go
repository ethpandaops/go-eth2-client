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

// Package version re-exports the data and builder versions of the spec
// package. The versions are defined in spec, as they are upstream; this package
// only exists so that code written against the fork's earlier layout, in which
// they lived here, keeps compiling.
package version

import (
	"github.com/ethpandaops/go-eth2-client/spec"
)

type (
	// BuilderVersion defines the builder spec version.
	BuilderVersion = spec.BuilderVersion
	// DataVersion defines the spec version of the data in a response.
	DataVersion = spec.DataVersion
)

const (
	// DataVersionUnknown is an unknown data version.
	DataVersionUnknown = spec.DataVersionUnknown
	// DataVersionPhase0 is data applicable for the initial release of the beacon chain.
	DataVersionPhase0 = spec.DataVersionPhase0
	// DataVersionAltair is data applicable for the Altair release of the beacon chain.
	DataVersionAltair = spec.DataVersionAltair
	// DataVersionBellatrix is data applicable for the Bellatrix release of the beacon chain.
	DataVersionBellatrix = spec.DataVersionBellatrix
	// DataVersionCapella is data applicable for the Capella release of the beacon chain.
	DataVersionCapella = spec.DataVersionCapella
	// DataVersionDeneb is data applicable for the Deneb release of the beacon chain.
	DataVersionDeneb = spec.DataVersionDeneb
	// DataVersionElectra is data applicable for the Electra release of the beacon chain.
	DataVersionElectra = spec.DataVersionElectra
	// DataVersionFulu is data applicable for the Fulu release of the beacon chain.
	DataVersionFulu = spec.DataVersionFulu
	// DataVersionGloas is data applicable for the Gloas release of the beacon chain.
	DataVersionGloas = spec.DataVersionGloas
	// DataVersionHeze is data applicable for the Heze release of the beacon chain.
	DataVersionHeze = spec.DataVersionHeze
	// DataVersionIzar is data applicable for the Izar release of the beacon chain.
	DataVersionIzar = spec.DataVersionIzar
	// DataVersionPQ is data applicable for the post-quantum (pq-orbit) fork of the beacon chain, built on Izar.
	DataVersionPQ = spec.DataVersionPQ

	// BuilderVersionV1 is applicable for the V1 release of the builder spec.
	BuilderVersionV1 = spec.BuilderVersionV1
)

// DataVersionFromString turns a fork string into a DataVersion
// returns an error if the fork is not recognized.
func DataVersionFromString(fork string) (DataVersion, error) {
	return spec.DataVersionFromString(fork)
}

// AddDataVersionAlias adds an alias for a data version.
func AddDataVersionAlias(alias string, version DataVersion) error {
	return spec.AddDataVersionAlias(alias, version)
}
