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

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// omissionClaimJSON is the spec representation of the struct.
type omissionClaimJSON struct {
	TransactionHash string `json:"transaction_hash"`
	EvaluationIndex string `json:"evaluation_index"`
}

// MarshalJSON implements json.Marshaler.
func (o *OmissionClaim) MarshalJSON() ([]byte, error) {
	return json.Marshal(&omissionClaimJSON{
		TransactionHash: fmt.Sprintf("%#x", o.TransactionHash),
		EvaluationIndex: strconv.FormatUint(o.EvaluationIndex, 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (o *OmissionClaim) UnmarshalJSON(input []byte) error {
	var data omissionClaimJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.TransactionHash == "" {
		return errors.New("transaction hash missing")
	}
	transactionHash, err := hex.DecodeString(strings.TrimPrefix(data.TransactionHash, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid transaction hash")
	}
	if len(transactionHash) != phase0.Hash32Length {
		return fmt.Errorf("incorrect length %d for transaction hash", len(transactionHash))
	}
	copy(o.TransactionHash[:], transactionHash)

	if data.EvaluationIndex == "" {
		return errors.New("evaluation index missing")
	}
	evaluationIndex, err := strconv.ParseUint(data.EvaluationIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid evaluation index")
	}
	o.EvaluationIndex = evaluationIndex

	return nil
}
