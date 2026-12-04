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

package http

import (
	"encoding/json"
)

// eventTopicFor returns the topic under which an event is to be handled, which
// is the topic the beacon node sent it on unless the data shows otherwise.
//
// Some consensus clients (e.g. Grandine post-Electra) emit SingleAttestation
// objects on the "attestation" topic instead of "single_attestation"; those are
// rerouted so that the event stream stays functional.
func eventTopicFor(topic string, data []byte) string {
	if topic == "attestation" && isSingleAttestationPayload(data) {
		return "single_attestation"
	}

	return topic
}

// isSingleAttestationPayload reports whether the JSON payload is a
// SingleAttestation rather than an aggregated Attestation.
//
// SingleAttestation is an Electra (EIP-7549) construct, so the probe never
// matches on pre-Electra forks: pre-Electra payloads always carry
// aggregation_bits and parse through the normal VersionedAttestation path.
func isSingleAttestationPayload(data []byte) bool {
	var probe struct {
		AttesterIndex *string `json:"attester_index"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return false
	}

	return probe.AttesterIndex != nil
}
