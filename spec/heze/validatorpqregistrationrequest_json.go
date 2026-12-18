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

package heze

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/codecs"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// validatorPQRegistrationRequestJSON is the spec representation of the struct.
type validatorPQRegistrationRequestJSON struct {
	SourceAddress   bellatrix.ExecutionAddress `json:"source_address"`
	ValidatorPubkey phase0.BLSPubKey           `json:"validator_pubkey"`
	PQData          string                     `json:"pq_data"`
	SweepThreshold  string                     `json:"sweep_threshold"`
}

// MarshalJSON implements json.Marshaler.
func (v *ValidatorPQRegistrationRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(&validatorPQRegistrationRequestJSON{
		SourceAddress:   v.SourceAddress,
		ValidatorPubkey: v.ValidatorPubkey,
		PQData:          fmt.Sprintf("%#x", v.PQData),
		SweepThreshold:  strconv.FormatUint(uint64(v.SweepThreshold), 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *ValidatorPQRegistrationRequest) UnmarshalJSON(input []byte) error {
	raw, err := codecs.RawJSON(&validatorPQRegistrationRequestJSON{}, input)
	if err != nil {
		return err
	}

	if err := v.SourceAddress.UnmarshalJSON(raw["source_address"]); err != nil {
		return errors.Wrap(err, "source_address")
	}

	if err := v.ValidatorPubkey.UnmarshalJSON(raw["validator_pubkey"]); err != nil {
		return errors.Wrap(err, "validator_pubkey")
	}

	var pqDataHex string
	if err := json.Unmarshal(raw["pq_data"], &pqDataHex); err != nil {
		return errors.Wrap(err, "pq_data")
	}

	if pqDataHex == "" {
		return errors.New("pq_data missing")
	}

	pqData, err := hex.DecodeString(strings.TrimPrefix(pqDataHex, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for pq_data")
	}

	if len(pqData) != len(v.PQData) {
		return fmt.Errorf("incorrect length %d for pq_data", len(pqData))
	}

	copy(v.PQData[:], pqData)

	sweepThreshold, err := unmarshalUint16(raw["sweep_threshold"])
	if err != nil {
		return errors.Wrap(err, "sweep_threshold")
	}

	v.SweepThreshold = sweepThreshold

	return nil
}
