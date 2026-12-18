// Copyright © 2025 - 2026 Attestant Limited.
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

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/pkg/errors"
)

// attestationIdentificationJSON contains fields that allow us to identify the attestation variant.
type attestationIdentificationJSON struct {
	CommitteeBits *string         `json:"committee_bits"`
	Signature     json.RawMessage `json:"signature"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedAttestation) UnmarshalJSON(input []byte) error {
	var id attestationIdentificationJSON
	if err := json.Unmarshal(input, &id); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	switch {
	case id.CommitteeBits != nil && bytes.HasPrefix(bytes.TrimSpace(id.Signature), []byte("[")):
		// PQ attestations carry one XMSS signature per attester.
		v.Version = DataVersionPQ
		v.PQ = &pq.Attestation{}

		return v.PQ.UnmarshalJSON(input)
	case id.CommitteeBits != nil && len(id.Signature) == 0:
		// Izar attestations carry no signature.
		v.Version = DataVersionIzar
		v.Izar = &izar.Attestation{}

		return v.Izar.UnmarshalJSON(input)
	case id.CommitteeBits != nil:
		v.Version = DataVersionElectra
		v.Electra = &electra.Attestation{}

		return v.Electra.UnmarshalJSON(input)
	default:
		v.Version = DataVersionPhase0
		v.Phase0 = &phase0.Attestation{}

		return v.Phase0.UnmarshalJSON(input)
	}
}
