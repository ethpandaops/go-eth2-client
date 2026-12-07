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

package pq

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// beaconBlockBodyJSON is the spec representation of the struct.
type beaconBlockBodyJSON struct {
	VRFReveal                 []string                   `json:"randao_reveal"`
	ETH1Data                  *phase0.ETH1Data           `json:"eth1_data"`
	Graffiti                  string                     `json:"graffiti"`
	XMSSProposerSlashings     []*ProposerSlashing        `json:"proposer_slashings"`
	AttesterSlashings         []*AttesterSlashing        `json:"attester_slashings"`
	Attestations              []*Attestation             `json:"attestations"`
	Deposits                  []*phase0.Deposit          `json:"deposits"`
	SignedExecutionPayloadBid *SignedExecutionPayloadBid `json:"signed_execution_payload_bid"`
	ParentExecutionRequests   *ExecutionRequests         `json:"parent_execution_requests"`
	AttestationProof          string                     `json:"proof"`
}

// MarshalJSON implements json.Marshaler.
func (b *BeaconBlockBody) MarshalJSON() ([]byte, error) {
	vRFReveal := make([]string, len(b.VRFReveal))
	for i := range b.VRFReveal {
		vRFReveal[i] = fmt.Sprintf("%#x", b.VRFReveal[i])
	}

	xMSSProposerSlashings := b.XMSSProposerSlashings
	if xMSSProposerSlashings == nil {
		xMSSProposerSlashings = []*ProposerSlashing{}
	}

	attesterSlashings := b.AttesterSlashings
	if attesterSlashings == nil {
		attesterSlashings = []*AttesterSlashing{}
	}

	attestations := b.Attestations
	if attestations == nil {
		attestations = []*Attestation{}
	}

	deposits := b.Deposits
	if deposits == nil {
		deposits = []*phase0.Deposit{}
	}

	return json.Marshal(&beaconBlockBodyJSON{
		VRFReveal:                 vRFReveal,
		ETH1Data:                  b.ETH1Data,
		Graffiti:                  fmt.Sprintf("%#x", b.Graffiti),
		XMSSProposerSlashings:     xMSSProposerSlashings,
		AttesterSlashings:         attesterSlashings,
		Attestations:              attestations,
		Deposits:                  deposits,
		SignedExecutionPayloadBid: b.SignedExecutionPayloadBid,
		ParentExecutionRequests:   b.ParentExecutionRequests,
		AttestationProof:          fmt.Sprintf("0x%x", b.AttestationProof),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *BeaconBlockBody) UnmarshalJSON(input []byte) error {
	var data beaconBlockBodyJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.VRFReveal == nil {
		return errors.New("randao reveal missing")
	}
	if len(data.VRFReveal) != len(b.VRFReveal) {
		return fmt.Errorf("incorrect length %d for randao reveal", len(data.VRFReveal))
	}
	for i := range data.VRFReveal {
		root, err := hex.DecodeString(strings.TrimPrefix(data.VRFReveal[i], "0x"))
		if err != nil {
			return errors.Wrap(err, "invalid value for randao reveal")
		}
		if len(root) != phase0.RootLength {
			return fmt.Errorf("incorrect length %d for randao reveal", len(root))
		}
		copy(b.VRFReveal[i][:], root)
	}

	if data.ETH1Data == nil {
		return errors.New("eth1 data missing")
	}
	b.ETH1Data = data.ETH1Data

	if data.Graffiti == "" {
		return errors.New("graffiti missing")
	}
	graffiti, err := hex.DecodeString(strings.TrimPrefix(data.Graffiti, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for graffiti")
	}
	if len(graffiti) != len(b.Graffiti) {
		return fmt.Errorf("incorrect length %d for graffiti", len(graffiti))
	}
	copy(b.Graffiti[:], graffiti)

	if data.XMSSProposerSlashings == nil {
		return errors.New("proposer slashings missing")
	}
	b.XMSSProposerSlashings = data.XMSSProposerSlashings

	if data.AttesterSlashings == nil {
		return errors.New("attester slashings missing")
	}
	b.AttesterSlashings = data.AttesterSlashings

	if data.Attestations == nil {
		return errors.New("attestations missing")
	}
	b.Attestations = data.Attestations

	if data.Deposits == nil {
		return errors.New("deposits missing")
	}
	b.Deposits = data.Deposits

	if data.SignedExecutionPayloadBid == nil {
		return errors.New("signed execution payload bid missing")
	}
	b.SignedExecutionPayloadBid = data.SignedExecutionPayloadBid

	if data.ParentExecutionRequests == nil {
		return errors.New("parent execution requests missing")
	}
	b.ParentExecutionRequests = data.ParentExecutionRequests

	if data.AttestationProof == "" {
		return errors.New("proof missing")
	}
	attestationProof, err := hex.DecodeString(strings.TrimPrefix(data.AttestationProof, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for proof")
	}
	b.AttestationProof = attestationProof

	return nil
}
