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

package izar

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/pkg/errors"
)

// executionPayloadEnvelopeJSON is the spec representation of the struct.
type executionPayloadEnvelopeJSON struct {
	Payload               *gloas.ExecutionPayload `json:"payload"`
	ExecutionRequests     *ExecutionRequests      `json:"execution_requests"`
	BuilderIndex          string                  `json:"builder_index"`
	BeaconBlockRoot       string                  `json:"beacon_block_root"`
	ParentBeaconBlockRoot string                  `json:"parent_beacon_block_root"`
}

// MarshalJSON implements json.Marshaler.
func (e *ExecutionPayloadEnvelope) MarshalJSON() ([]byte, error) {
	return json.Marshal(&executionPayloadEnvelopeJSON{
		Payload:               e.Payload,
		ExecutionRequests:     e.ExecutionRequests,
		BuilderIndex:          fmt.Sprintf("%d", e.BuilderIndex),
		BeaconBlockRoot:       fmt.Sprintf("%#x", e.BeaconBlockRoot),
		ParentBeaconBlockRoot: fmt.Sprintf("%#x", e.ParentBeaconBlockRoot),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *ExecutionPayloadEnvelope) UnmarshalJSON(input []byte) error {
	var data executionPayloadEnvelopeJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.Payload == nil {
		return errors.New("payload missing")
	}
	e.Payload = data.Payload

	if data.ExecutionRequests == nil {
		return errors.New("execution requests missing")
	}
	e.ExecutionRequests = data.ExecutionRequests

	if data.BuilderIndex == "" {
		return errors.New("builder index missing")
	}
	builderIndex, err := strconv.ParseUint(data.BuilderIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for builder index")
	}
	e.BuilderIndex = gloas.BuilderIndex(builderIndex)

	if data.BeaconBlockRoot == "" {
		return errors.New("beacon block root missing")
	}
	beaconBlockRoot, err := hex.DecodeString(strings.TrimPrefix(data.BeaconBlockRoot, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for beacon block root")
	}
	if len(beaconBlockRoot) != len(e.BeaconBlockRoot) {
		return fmt.Errorf("incorrect length %d for beacon block root", len(beaconBlockRoot))
	}
	copy(e.BeaconBlockRoot[:], beaconBlockRoot)

	if data.ParentBeaconBlockRoot == "" {
		return errors.New("parent beacon block root missing")
	}
	parentBeaconBlockRoot, err := hex.DecodeString(strings.TrimPrefix(data.ParentBeaconBlockRoot, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for parent beacon block root")
	}
	if len(parentBeaconBlockRoot) != len(e.ParentBeaconBlockRoot) {
		return fmt.Errorf("incorrect length %d for parent beacon block root", len(parentBeaconBlockRoot))
	}
	copy(e.ParentBeaconBlockRoot[:], parentBeaconBlockRoot)

	return nil
}
