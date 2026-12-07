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

package v1

import (
	"encoding/json"

	"github.com/ethpandaops/go-eth2-client/internal/eventtopic"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// eventTopics is the single list of supported event topics, each with the type into which the
// data of its events decodes. SupportedEventTopics and Event.UnmarshalJSON are derived from it,
// and the HTTP and multi clients reach it through the eventtopic package, with which it is
// registered. The catalog is pinned to beacon-APIs commit ef98d512c03c8ca6b9d7cbdc45b9293ec2b24722:
// https://github.com/ethereum/beacon-APIs/blob/ef98d512c03c8ca6b9d7cbdc45b9293ec2b24722/apis/eventstream/index.yaml.
// blob_sidecar is accepted for compatibility but is not in that catalog.
var eventTopics = []eventtopic.Descriptor{
	eventtopic.New[spec.VersionedAttestation]("attestation"),
	eventtopic.New[electra.AttesterSlashing]("attester_slashing"),
	eventtopic.New[BlobSidecarEvent]("blob_sidecar"),
	eventtopic.New[BlockEvent]("block"),
	eventtopic.New[BlockGossipEvent]("block_gossip"),
	eventtopic.New[capella.SignedBLSToExecutionChange]("bls_to_execution_change"),
	eventtopic.New[ChainReorgEvent]("chain_reorg"),
	eventtopic.New[altair.SignedContributionAndProof]("contribution_and_proof"),
	eventtopic.New[DataColumnSidecarEvent]("data_column_sidecar"),
	eventtopic.New[ExecutionPayloadEvent]("execution_payload"),
	eventtopic.New[ExecutionPayloadAvailableEvent]("execution_payload_available"),
	// Not NewVersioned: the bid changes shape in Heze, so no single fork's container holds every
	// event.  VersionedSignedExecutionPayloadBid unwraps itself into the field of the event's fork.
	eventtopic.New[spec.VersionedSignedExecutionPayloadBid]("execution_payload_bid"),
	eventtopic.New[ExecutionPayloadGossipEvent]("execution_payload_gossip"),
	eventtopic.New[FastConfirmationEvent]("fast_confirmation"),
	eventtopic.New[FinalizedCheckpointEvent]("finalized_checkpoint"),
	eventtopic.New[HeadEvent]("head"),
	// Not NewVersioned: head_v2 has one shape for every fork, so no fork check is needed, and a
	// fixed fork would drop every head_v2 event of another fork. HeadEventV2 unwraps itself, keeps
	// the parsed version and rejects a missing or unrecognised one, as the light-client topics do.
	eventtopic.New[HeadEventV2]("head_v2"),
	// inclusion_list is the EIP-7805 (FOCIL) topic, which upstream does not carry yet.
	eventtopic.New[InclusionListEvent]("inclusion_list"),
	eventtopic.New[LightClientFinalityUpdateEvent]("light_client_finality_update"),
	eventtopic.New[LightClientOptimisticUpdateEvent]("light_client_optimistic_update"),
	// Not NewVersioned: the message carries an XMSS signature in PQ, so no single fork's
	// container holds every event.  VersionedPayloadAttestationMessage unwraps itself into the
	// field of the event's fork.
	eventtopic.New[spec.VersionedPayloadAttestationMessage]("payload_attestation_message"),
	eventtopic.New[PayloadAttributesEvent]("payload_attributes"),
	eventtopic.NewVersioned[gloas.SignedProposerPreferences]("proposer_preferences", spec.DataVersionGloas),
	eventtopic.New[phase0.ProposerSlashing]("proposer_slashing"),
	eventtopic.New[electra.SingleAttestation]("single_attestation").WithFallback(decodePQSingleAttestation),
	eventtopic.New[phase0.SignedVoluntaryExit]("voluntary_exit"),
}

// eventTopicsByName is eventTopics by name.
var eventTopicsByName = func() map[string]eventtopic.Descriptor {
	byName := make(map[string]eventtopic.Descriptor, len(eventTopics))
	for _, topic := range eventTopics {
		byName[topic.Name()] = topic
	}

	return byName
}()

// SupportedEventTopics is a map of supported event topics.  It is informational and legacy: the
// clients validate Events() subscriptions against the topics themselves, so changing it has no effect.
var SupportedEventTopics = func() map[string]bool {
	supported := make(map[string]bool, len(eventTopics))
	for _, topic := range eventTopics {
		supported[topic.Name()] = true
	}

	return supported
}()

func init() {
	eventtopic.Register(eventTopics...)
}

// decodePQSingleAttestation decodes a PQ single_attestation event. A PQ payload carries an XMSS
// signature that does not fit the Electra container, so it is returned as an Electra single
// attestation without its signature: the event handlers are typed on the Electra container.
func decodePQSingleAttestation(input []byte) (*electra.SingleAttestation, error) {
	data := &pq.SingleAttestation{}
	if err := json.Unmarshal(input, data); err != nil {
		return nil, err
	}

	return &electra.SingleAttestation{
		CommitteeIndex: data.CommitteeIndex,
		AttesterIndex:  data.AttesterIndex,
		Data:           data.Data,
	}, nil
}
