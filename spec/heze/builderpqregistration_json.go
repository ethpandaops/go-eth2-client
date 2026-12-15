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
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// builderPQRegistrationJSON is the spec representation of the struct.
type builderPQRegistrationJSON struct {
	BuilderPubkey phase0.BLSPubKey `json:"builder_pubkey"`
	PQData        string           `json:"pq_data"`
	Slot          string           `json:"slot"`
}

// MarshalJSON implements json.Marshaler.
func (b *BuilderPQRegistration) MarshalJSON() ([]byte, error) {
	return json.Marshal(&builderPQRegistrationJSON{
		BuilderPubkey: b.BuilderPubkey,
		PQData:        fmt.Sprintf("%#x", b.PQData),
		Slot:          strconv.FormatUint(uint64(b.Slot), 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *BuilderPQRegistration) UnmarshalJSON(input []byte) error {
	raw, err := codecs.RawJSON(&builderPQRegistrationJSON{}, input)
	if err != nil {
		return err
	}

	if err := b.BuilderPubkey.UnmarshalJSON(raw["builder_pubkey"]); err != nil {
		return errors.Wrap(err, "builder_pubkey")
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

	if len(pqData) != len(b.PQData) {
		return fmt.Errorf("incorrect length %d for pq_data", len(pqData))
	}

	copy(b.PQData[:], pqData)

	if err := b.Slot.UnmarshalJSON(raw["slot"]); err != nil {
		return errors.Wrap(err, "slot")
	}

	return nil
}
