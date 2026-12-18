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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	apiv1gloas "github.com/ethpandaops/go-eth2-client/api/v1/gloas"
	apiv1heze "github.com/ethpandaops/go-eth2-client/api/v1/heze"
	apiv1izar "github.com/ethpandaops/go-eth2-client/api/v1/izar"
	apiv1pq "github.com/ethpandaops/go-eth2-client/api/v1/pq"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	dynssz "github.com/pk910/dynamic-ssz"
	"go.opentelemetry.io/otel"
)

// maxProposalValueDigits bounds the length of a value header before it is
// parsed.  The total supply of ether is under 10^27 wei, so 40 digits leaves
// generous room for any real value while keeping a hostile one cheap to reject.
const maxProposalValueDigits = 40

// maxEPBSResponseSize bounds the bodies of the ePBS fetch endpoints that pass
// it explicitly.  Those bodies are an execution payload envelope or a
// payload-attestation datum or pool, so 64MiB is orders of magnitude above any
// legitimate response while capping a hostile or runaway one.  Block production
// is the one ePBS endpoint whose response can be far larger, and it passes its
// own limit below rather than raising this one for everybody.
const maxEPBSResponseSize = 64 * 1024 * 1024

// maxEPBSProposalResponseSize bounds a full SSZ payload-included block
// production response.  It is an allocation budget, not the protocol's static
// maximum: readResponseBody has to buffer a body in full before it can reject
// it, so a limit derived from the pinned Gloas worst case -- 4096 128KiB blobs
// plus 33,554,432 KZG proofs, upwards of 2GiB -- is one the process cannot
// survive reaching, and admitting a body just under it is no better.  Every
// live preset proposes orders of magnitude below this.  A legitimate response
// refused here fails loudly with the limit in the message, so a future preset
// that genuinely outgrows it needs this raised deliberately;
// TestEPBSProposalResponseLimitsAreSurvivable holds the ceiling it must respect.
const maxEPBSProposalResponseSize = 256 * 1024 * 1024

// maxEPBSProposalJSONResponseSize covers the same response as JSON, whose hex
// costs slightly over two bytes per SSZ byte.  It is therefore a marginally
// tighter bound on the payload than its SSZ counterpart rather than an equal
// one, which the headroom above makes immaterial.
const maxEPBSProposalJSONResponseSize = 512 * 1024 * 1024

// EPBSProposal fetches a potential ePBS beacon block for signing.
func (s *Service) EPBSProposal(ctx context.Context,
	opts *api.EPBSProposalOpts,
) (
	*api.Response[*api.VersionedEPBSProposal],
	error,
) {
	ctx, span := otel.Tracer("attestantio.go-eth2-client.http").Start(ctx, "EPBSProposal")
	defer span.End()

	if err := s.assertIsSynced(ctx); err != nil {
		return nil, err
	}

	query, err := epbsProposalQuery(opts)
	if err != nil {
		return nil, err
	}

	if err := validateBuilderConfig(opts.BuilderConfig, opts.Slot); err != nil {
		return nil, err
	}

	body, contentType, err := s.marshalRequestBody(ctx, opts.BuilderConfig)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/eth/v4/validator/blocks/%d", opts.Slot)
	headers := map[string]string{
		"Accept":                contentType.MediaType(),
		"Eth-Consensus-Version": s.epbsProposalVersion(ctx, opts.Slot).String(),
	}

	responseLimit := maxEPBSProposalResponseSize
	if contentType == ContentTypeJSON {
		responseLimit = maxEPBSProposalJSONResponseSize
	}

	httpResponse, err := s.postWithResponseLimit(
		ctx,
		endpoint,
		query,
		&opts.Common,
		bytes.NewReader(body),
		contentType,
		headers,
		responseLimit,
	)
	if err != nil {
		return nil, errors.Join(errors.New("failed to request epbs beacon block proposal"), err)
	}
	if err := populateConsensusVersionFromHeaders(httpResponse); err != nil {
		return nil, err
	}

	response, err := s.epbsProposalFromResponse(ctx, httpResponse)
	if err != nil {
		return nil, err
	}

	if err := s.assertEPBSProposalMatchesRequest(response.Data, opts); err != nil {
		return nil, err
	}
	builderURL := headerValue(httpResponse.headers, "Eth-Builder-Url")
	selfBuildIndex, err := s.builderIndexSelfBuild(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateEPBSProposalExecutionValue(response.Data, opts.BuilderConfig, builderURL, selfBuildIndex); err != nil {
		return nil, err
	}

	return response, nil
}

// epbsProposalVersion returns the fork of a proposal for the given slot, falling
// back to Gloas if the node's spec does not say.
func (s *Service) epbsProposalVersion(ctx context.Context, slot phase0.Slot) spec.DataVersion {
	response, err := s.Spec(ctx, &api.SpecOpts{})
	if err != nil {
		return spec.DataVersionGloas
	}

	return epbsProposalVersionFromSpec(response.Data, slot)
}

// epbsProposalVersionFromSpec returns the fork of a proposal for the given slot.
func epbsProposalVersionFromSpec(specData map[string]any, slot phase0.Slot) spec.DataVersion {
	slotsPerEpoch, ok := specData["SLOTS_PER_EPOCH"].(uint64)
	if !ok || slotsPerEpoch == 0 {
		return spec.DataVersionGloas
	}

	epoch := uint64(slot) / slotsPerEpoch

	if pqForkEpoch, ok := specData["PQ_FORK_EPOCH"].(uint64); ok && epoch >= pqForkEpoch {
		return spec.DataVersionPQ
	}

	if izarForkEpoch, ok := specData["IZAR_FORK_EPOCH"].(uint64); ok && epoch >= izarForkEpoch {
		return spec.DataVersionIzar
	}

	if hezeForkEpoch, ok := specData["HEZE_FORK_EPOCH"].(uint64); ok && epoch >= hezeForkEpoch {
		return spec.DataVersionHeze
	}

	return spec.DataVersionGloas
}

// assertEPBSProposalMatchesRequest checks the returned proposal matches the request.
func (s *Service) assertEPBSProposalMatchesRequest(proposal *api.VersionedEPBSProposal,
	opts *api.EPBSProposalOpts,
) error {
	blockSlot, err := proposal.Slot()
	if err != nil {
		return err
	}

	if blockSlot != opts.Slot {
		return errors.Join(
			fmt.Errorf("epbs beacon block proposal for slot %d; expected %d", blockSlot, opts.Slot),
			client.ErrInconsistentResult,
		)
	}

	// A node must not include a payload that was not requested.
	if proposal.ExecutionPayloadIncluded && !*opts.IncludePayload {
		return errors.Join(
			fmt.Errorf("epbs beacon block proposal has execution payload included %t; expected %t",
				proposal.ExecutionPayloadIncluded, *opts.IncludePayload),
			client.ErrInconsistentResult,
		)
	}

	// Only check the RANDAO reveal if we are not connected to DVT middleware,
	// as the returned values will be decided by the middleware.
	if s.connectedToDVTMiddleware {
		return nil
	}

	if proposal.Version == spec.DataVersionIzar || proposal.Version == spec.DataVersionPQ {
		return assertEPBSProposalVRFRevealMatchesRequest(proposal, opts)
	}

	blockRandaoReveal, err := proposal.RandaoReveal()
	if err != nil {
		return err
	}

	if !bytes.Equal(blockRandaoReveal[:], opts.RandaoReveal[:]) {
		return errors.Join(
			fmt.Errorf("epbs beacon block proposal has RANDAO reveal %#x; expected %#x",
				blockRandaoReveal[:], opts.RandaoReveal[:]),
			client.ErrInconsistentResult,
		)
	}

	return nil
}

func assertEPBSProposalVRFRevealMatchesRequest(proposal *api.VersionedEPBSProposal, opts *api.EPBSProposalOpts) error {
	blockVRFReveal, err := proposal.VRFReveal()
	if err != nil {
		return err
	}

	if opts.VRFReveal == nil || blockVRFReveal != *opts.VRFReveal {
		return errors.Join(
			errors.New("epbs beacon block proposal has a different VRF reveal than requested"),
			client.ErrInconsistentResult,
		)
	}

	return nil
}

// staticBuilderIndexSelfBuild is the mainnet value of the BUILDER_INDEX_SELF_BUILD
// spec constant, the bid builder index that marks a proposer self-build.  It is
// a configurable spec value rather than a fixed sentinel, so a custom preset can
// move it; builderIndexSelfBuild reads it from the node in that case.
const staticBuilderIndexSelfBuild = gloas.BuilderIndex(^uint64(0))

// builderIndexSelfBuild returns the builder index that marks a self-built bid.
func (s *Service) builderIndexSelfBuild(ctx context.Context) (gloas.BuilderIndex, error) {
	if !s.customSpecSupport {
		return staticBuilderIndexSelfBuild, nil
	}

	response, err := s.Spec(ctx, &api.SpecOpts{})
	if err != nil {
		return 0, err
	}

	// BUILDER_INDEX_SELF_BUILD arrived with Gloas, so a node on an earlier
	// release does not serve it.  Absence is not an error: fall back to the
	// mainnet value, which is what such a node is using anyway.
	raw, exists := response.Data["BUILDER_INDEX_SELF_BUILD"]
	if !exists {
		return staticBuilderIndexSelfBuild, nil
	}
	value, isCorrectType := raw.(uint64)
	if !isCorrectType {
		return 0, ErrIncorrectType
	}

	return gloas.BuilderIndex(value), nil
}

// validateEPBSProposalExecutionValue checks the bid a proposal commits to against
// the policy that was requested, and checks the execution value the node reported
// against the bid that is signed in the block.  A value the block gives no way to
// check -- because the winning builder cannot be identified, or the bid is
// self-built -- is cleared rather than passed on, so a caller ranking proposals
// never treats an unverified number as a verified one.
func validateEPBSProposalExecutionValue(proposal *api.VersionedEPBSProposal,
	config *gloas.BuilderConfig,
	builderURL string,
	selfBuildIndex gloas.BuilderIndex,
) error {
	bid, err := epbsProposalBid(proposal)
	if err != nil {
		return err
	}

	// The bid checks below run whether or not the node sent a value header.
	// They are statements about the block, and the header is the node's to
	// omit, so gating them on it would let a node skip them by leaving it out.
	if bid.builderIndex == selfBuildIndex {
		if bid.value != 0 {
			return errors.Join(errors.New("self-built execution payload bid has non-zero value"), client.ErrInconsistentResult)
		}
		proposal.ExecutionValue = nil

		return nil
	}

	policy := config
	if builderURL != "" {
		entry := builderEntryForURL(config, builderURL)
		if entry == nil {
			proposal.ExecutionValue = nil

			return nil
		}

		// A builder-API bid is judged against the entry it was solicited
		// under, not the config-wide minimum, which gates p2p bids only.
		policy = &gloas.BuilderConfig{MinBid: entry.MinBid, Builders: []*gloas.BuilderEntry{entry}}
	} else if bid.executionPayment != 0 {
		// No builder URL means p2p or self-build.  The cap a p2p payment
		// counts up to is the maximum over the configured entries whose
		// pubkeys include the bidding builder's, and the block carries no
		// pubkey to resolve the builder index against, so the payment -- and
		// with it the value -- cannot be checked here.
		proposal.ExecutionValue = nil

		return nil
	}

	// The proposer's take counts the execution payment only up to the cap of
	// the entry the bid was solicited under.  A p2p bid has no such entry, and
	// the payment check above is what makes a zero cap right for it.
	maxPayment := phase0.Gwei(0)
	if len(policy.Builders) == 1 {
		maxPayment = policy.Builders[0].MaxExecutionPayment
	}
	payment := min(bid.executionPayment, maxPayment)

	value := new(big.Int).SetUint64(uint64(bid.value))
	total := new(big.Int).Add(value, new(big.Int).SetUint64(uint64(payment)))
	if total.Cmp(new(big.Int).SetUint64(uint64(policy.MinBid))) < 0 {
		return errors.Join(errors.New("execution payload bid below minimum"), client.ErrInconsistentResult)
	}

	if proposal.ExecutionValue == nil {
		return nil
	}

	// beacon-APIs calls the reported value "the total value of the builder bid"
	// without saying whether the execution payment is part of that total.
	// Prysm reports the bid value alone; the wording equally admits value plus
	// the payment the proposer actually collects.  Both ends of that bracket
	// are bound to the signed bid, so a value inside it is accepted rather than
	// failing the proposal over a reading of an ambiguous sentence.
	gwei := big.NewInt(1_000_000_000)
	low := value.Mul(value, gwei)
	high := total.Mul(total, gwei)
	if proposal.ExecutionValue.Cmp(low) < 0 || proposal.ExecutionValue.Cmp(high) > 0 {
		return errors.Join(errors.New("execution payload value does not match bid"), client.ErrInconsistentResult)
	}

	return nil
}

func builderEntryForURL(config *gloas.BuilderConfig, builderURL string) *gloas.BuilderEntry {
	var entry *gloas.BuilderEntry
	for _, candidate := range config.Builders {
		if string(candidate.URL) == builderURL {
			if entry != nil {
				return nil
			}

			entry = candidate
		}
	}

	return entry
}

func headerValue(headers map[string]string, name string) string {
	for key, value := range headers {
		if strings.EqualFold(key, name) {
			return value
		}
	}

	return ""
}

// epbsProposalQuery validates the options and builds the endpoint's query
// string.  Both required parameters are checked here, before anything reaches
// the network.
func epbsProposalQuery(opts *api.EPBSProposalOpts) (string, error) {
	if opts == nil {
		return "", client.ErrNoOptions
	}

	if opts.Slot == 0 {
		return "", errors.Join(errors.New("no slot specified"), client.ErrInvalidOptions)
	}

	// The spec marks include_payload required with no default, and the two
	// modes are not interchangeable: false constrains the block to being
	// published through the node that produced it.  There is no safe value to
	// assume, so an unset one is refused.
	if opts.IncludePayload == nil {
		return "", errors.Join(errors.New("no payload inclusion specified"), client.ErrInvalidOptions)
	}

	query := fmt.Sprintf("randao_reveal=%#x&graffiti=%#x&include_payload=%t",
		opts.RandaoReveal, opts.Graffiti, *opts.IncludePayload)

	if opts.VRFReveal != nil {
		reveal := make([]byte, 0, len(opts.VRFReveal)*len(opts.VRFReveal[0]))
		for i := range opts.VRFReveal {
			reveal = append(reveal, opts.VRFReveal[i][:]...)
		}

		query = fmt.Sprintf("randao_reveal=%#x&graffiti=%#x&include_payload=%t",
			reveal, opts.Graffiti, *opts.IncludePayload)
	}

	if opts.SkipRandaoVerification {
		if !opts.RandaoReveal.IsInfinity() {
			return "", errors.Join(
				errors.New("randao reveal must be point at infinity if skip randao verification is set"),
				client.ErrInvalidOptions,
			)
		}

		query += "&skip_randao_verification"
	}

	return query, nil
}

func validateBuilderConfig(config *gloas.BuilderConfig, slot phase0.Slot) error {
	if config == nil {
		return errors.Join(errors.New("no builder config supplied"), client.ErrInvalidOptions)
	}
	// An empty builders list is a legitimate request -- it solicits no builder
	// bids, leaving only p2p ones -- so only the endpoint's maximum is enforced
	// here.  A nil slice says the same thing as an empty one and encodes
	// identically in both JSON and SSZ, so it is accepted too.
	if len(config.Builders) > 64 {
		return errors.Join(errors.New("too many builders supplied"), client.ErrInvalidOptions)
	}

	for i, builder := range config.Builders {
		if builder == nil {
			return errors.Join(fmt.Errorf("builder %d missing", i), client.ErrInvalidOptions)
		}
		if len(builder.URL) == 0 || len(builder.URL) > 2048 || !utf8.Valid(builder.URL) {
			return errors.Join(fmt.Errorf("builder %d has invalid URL", i), client.ErrInvalidOptions)
		}
		auth := builder.Auth
		if auth == nil || auth.Message == nil || len(auth.Message.Data) == 0 || len(auth.Message.Data) > 4096 {
			return errors.Join(fmt.Errorf("builder %d has invalid authorization", i), client.ErrInvalidOptions)
		}
		// The authorization slot is verified by the builder rather than by the
		// beacon node, so a stale one is not rejected anywhere on the request
		// path: the node forwards it, the builder declines to bid, and the
		// proposal succeeds on a p2p or local build with no error raised.
		// Refusing it here is the only point at which the caller learns.
		if auth.Message.Slot != slot {
			return errors.Join(
				fmt.Errorf("builder %d has authorization for slot %d, not %d", i, auth.Message.Slot, slot),
				client.ErrInvalidOptions,
			)
		}
		if len(builder.BuilderPubkeys) > 64 {
			return errors.Join(fmt.Errorf("builder %d has too many public keys", i), client.ErrInvalidOptions)
		}
	}

	return nil
}

func populateConsensusVersionFromHeaders(res *httpResponse) error {
	for key, value := range res.headers {
		if !strings.EqualFold(key, "Eth-Consensus-Version") {
			continue
		}

		if err := res.consensusVersion.UnmarshalJSON(fmt.Appendf(nil, "%q", value)); err != nil {
			return errors.Join(errors.New("failed to parse consensus version"), err)
		}

		return nil
	}

	return errors.New("no Eth-Consensus-Version header in epbs proposal response")
}

// epbsProposalFromResponse decodes a fetched ePBS block-production response.
// It is separate from the fetch so that the paths a live node will not produce
// on demand remain testable without one.
func (s *Service) epbsProposalFromResponse(ctx context.Context,
	res *httpResponse,
) (
	*api.Response[*api.VersionedEPBSProposal],
	error,
) {
	if res.consensusVersion != spec.DataVersionGloas && res.consensusVersion != spec.DataVersionHeze &&
		res.consensusVersion != spec.DataVersionIzar && res.consensusVersion != spec.DataVersionPQ {
		return nil, fmt.Errorf("epbs proposal not available for version %s", res.consensusVersion)
	}

	proposal := &api.VersionedEPBSProposal{
		Version: res.consensusVersion,
	}
	metadata := metadataFromHeaders(res.headers)

	if err := populateEPBSProposalValuesFromHeaders(proposal, res.headers); err != nil {
		return nil, err
	}

	// Custom presets require a request-scoped codec.  The same codec that
	// decodes the proposal has to compute its body root below: the generated
	// HashTreeRoot methods inline mainnet preset sizes and are wrong on any
	// other preset, and that applies just as much to a JSON-decoded proposal
	// as to an SSZ-decoded one.
	ds, err := s.dynSSZForRequest(ctx)
	if err != nil {
		return nil, err
	}

	switch res.contentType {
	case ContentTypeSSZ:
		included, err := epbsPayloadIncludedFromHeaders(res.headers)
		if err != nil {
			return nil, err
		}

		proposal.ExecutionPayloadIncluded = included

		if err = ds.UnmarshalSSZ(newEPBSProposalData(proposal), res.body); err != nil {
			return nil, errors.Join(
				fmt.Errorf("failed to decode %s SSZ epbs proposal", res.consensusVersion),
				err,
			)
		}
	case ContentTypeJSON:
		jsonMetadata, err := decodeEPBSProposalJSON(res.body, proposal)
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("failed to decode %s JSON epbs proposal", res.consensusVersion),
				err,
			)
		}

		maps.Copy(metadata, jsonMetadata)
	default:
		return nil, fmt.Errorf("unhandled content type %v", res.contentType)
	}

	// Neither an absent data key nor an explicit null leaves a proposal behind.
	// Returning success here would hand back a value whose every accessor
	// errors, discovered only by whichever the caller reaches first.
	if proposal.IsEmpty() {
		return nil, fmt.Errorf("no %s epbs proposal in response", res.consensusVersion)
	}

	body := epbsProposalBody(proposal)
	if body == nil {
		return nil, fmt.Errorf("no %s beacon block body in response", res.consensusVersion)
	}

	bid, err := epbsProposalBid(proposal)
	if err != nil {
		return nil, err
	}

	builderIndex := bid.builderIndex
	proposal.BuilderIndex = &builderIndex

	// This is the one place BeaconBlockBodyRoot is set: ds is the codec that
	// decoded the block above, so this is the only spec-aware root available.
	// Every downstream consumer -- BodyRoot(), Root() and the guard below --
	// relies on this being correct rather than falling back to the generated,
	// mainnet-baked Body.HashTreeRoot().
	bodyRootRaw, err := ds.HashTreeRoot(body)
	if err != nil {
		return nil, errors.Join(errors.New("failed to compute epbs proposal body root"), err)
	}

	bodyRoot := phase0.Root(bodyRootRaw)
	proposal.BeaconBlockBodyRoot = &bodyRoot

	if proposal.ExecutionPayloadIncluded {
		if err := assertIncludedEPBSProposalEnvelopeMatchesBlock(proposal, ds); err != nil {
			return nil, err
		}
	}

	return &api.Response[*api.VersionedEPBSProposal]{
		Data:     proposal,
		Metadata: metadata,
	}, nil
}

// populateEPBSProposalValuesFromHeaders reads the value components from response headers.
func populateEPBSProposalValuesFromHeaders(proposal *api.VersionedEPBSProposal,
	headers map[string]string,
) error {
	for k, v := range headers {
		var target **big.Int

		switch {
		case strings.EqualFold(k, "Eth-Consensus-Block-Value"):
			target = &proposal.ConsensusValue
		case strings.EqualFold(k, "Eth-Execution-Payload-Value"):
			target = &proposal.ExecutionValue
		default:
			continue
		}

		// Bound the input before parsing it.  big.Int.SetString is quadratic in
		// the length of its input, and this is a response header, so its length
		// is chosen by the node: a multi-megabyte value takes minutes to parse,
		// and it is parsed after the request's own deadline has been released,
		// so no caller timeout interrupts it.  A block's worth of wei needs 30
		// digits at the very most, well inside this.
		if len(v) > maxProposalValueDigits {
			return fmt.Errorf("proposal header %s has %d digits; more than the %d a value can need",
				k, len(v), maxProposalValueDigits)
		}

		value, isValid := new(big.Int).SetString(v, 10)
		if !isValid {
			return fmt.Errorf("proposal header %s %s not a valid integer", k, v)
		}

		if value.Sign() < 0 {
			return fmt.Errorf("proposal header %s %s is negative", k, v)
		}

		*target = value
	}

	return nil
}

// epbsPayloadIncludedFromHeaders reads the payload-inclusion flag from the
// Eth-Execution-Payload-Included response header, which is the only place it
// appears when the body is SSZ.  A missing or malformed value is an error
// rather than a default: it selects which container the body holds, so guessing
// would decode block contents as a bare block and discard the envelope, blobs
// and proofs the caller needs to publish.
func epbsPayloadIncludedFromHeaders(headers map[string]string) (bool, error) {
	for k, v := range headers {
		if !strings.EqualFold(k, "Eth-Execution-Payload-Included") {
			continue
		}

		included, err := strconv.ParseBool(v)
		if err != nil {
			// Report the header's name but not its value.  Its length is the
			// node's to choose, so echoing it puts however many megabytes the
			// node felt like sending into an error string and then into a log.
			return false, errors.New("proposal header Eth-Execution-Payload-Included is not a valid boolean")
		}

		return included, nil
	}

	return false, errors.New("no Eth-Execution-Payload-Included header in epbs proposal response")
}

// decodeEPBSProposalJSON reads the payload-inclusion flag from a JSON response
// body and decodes the data into the container it selects.  The flag selects
// which of the two containers the data field carries, so it has to be read
// before the data itself can be decoded.
func decodeEPBSProposalJSON(body []byte, proposal *api.VersionedEPBSProposal) (map[string]any, error) {
	response := make(map[string]json.RawMessage)
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, errors.Join(errors.New("failed to parse epbs proposal response"), err)
	}

	raw, exists := response["execution_payload_included"]
	if !exists {
		return nil, errors.New("no execution_payload_included in epbs proposal response")
	}
	var included *bool
	if err := json.Unmarshal(raw, &included); err != nil {
		return nil, errors.Join(errors.New("failed to unmarshal execution_payload_included"), err)
	}
	if included == nil {
		return nil, errors.New("execution_payload_included cannot be null")
	}
	proposal.ExecutionPayloadIncluded = *included

	data, exists := response["data"]
	if !exists || string(data) == "null" {
		return nil, fmt.Errorf("no %s epbs proposal in response", proposal.Version)
	}
	if err := json.Unmarshal(data, newEPBSProposalData(proposal)); err != nil {
		return nil, errors.Join(errors.New("failed to unmarshal data"), err)
	}

	metadata := make(map[string]any, len(response))
	for key, raw := range response {
		if key == "data" {
			continue
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, errors.Join(fmt.Errorf("failed to unmarshal metadata %s", key), err)
		}
		metadata[key] = value
	}

	return metadata, nil
}

// assertIncludedEPBSProposalEnvelopeMatchesBlock checks that the execution
// payload envelope that travelled with a proposal is for the block it
// travelled with.  It uses proposal.Root() rather than
// the contents block's own HashTreeRoot(): the latter is the generated,
// mainnet-baked hasher this package's body-root fix exists to avoid, so
// calling it here would let the exact bug back in through the guard meant to
// catch it.  Root() shares its computation with every other consumer of the
// block root, so the guard and a proposer's signature cannot disagree.
func assertIncludedEPBSProposalEnvelopeMatchesBlock(proposal *api.VersionedEPBSProposal, ds *dynssz.DynSsz) error {
	envelope, err := proposal.ExecutionPayloadEnvelope()
	if err != nil {
		return errors.New("no block contents in epbs proposal response")
	}

	bid, err := epbsProposalBid(proposal)
	if err != nil {
		return err
	}

	blockRoot, err := proposal.Root()
	if err != nil {
		return errors.Join(errors.New("failed to hash epbs proposal block"), err)
	}

	envelopeBlockRoot, err := envelope.BeaconBlockRoot()
	if err != nil || envelopeBlockRoot != blockRoot {
		return errors.Join(errors.New("execution payload envelope is for a different block"), client.ErrInconsistentResult)
	}

	envelopeBuilderIndex, err := envelope.BuilderIndex()
	if err != nil || envelopeBuilderIndex != bid.builderIndex {
		return errors.Join(errors.New("execution payload envelope builder index does not match bid"), client.ErrInconsistentResult)
	}

	payload, err := envelope.Payload()
	if err != nil || payload == nil || payload.BlockHash != bid.blockHash {
		return errors.Join(errors.New("execution payload block hash does not match bid"), client.ErrInconsistentResult)
	}

	envelopeParentRoot, err := envelope.ParentBeaconBlockRoot()
	if err != nil || envelopeParentRoot != bid.parentBlockRoot {
		return errors.Join(errors.New("execution payload envelope parent root does not match bid"), client.ErrInconsistentResult)
	}

	executionRequests := epbsEnvelopeExecutionRequests(envelope)
	if executionRequests == nil {
		return errors.Join(errors.New("execution payload envelope has no execution requests"), client.ErrInconsistentResult)
	}

	executionRequestsRoot, err := ds.HashTreeRoot(executionRequests)
	if err != nil {
		return errors.Join(errors.New("failed to hash execution payload envelope requests"), err)
	}

	if phase0.Root(executionRequestsRoot) != bid.executionRequestsRoot {
		return errors.Join(errors.New("execution payload envelope requests do not match bid"), client.ErrInconsistentResult)
	}

	return nil
}

// epbsEnvelopeExecutionRequests returns the execution requests container of an envelope, or nil.
func epbsEnvelopeExecutionRequests(envelope *spec.VersionedExecutionPayloadEnvelope) any {
	switch envelope.Version {
	case spec.DataVersionGloas:
		if envelope.Gloas == nil || envelope.Gloas.ExecutionRequests == nil {
			return nil
		}

		return envelope.Gloas.ExecutionRequests
	case spec.DataVersionHeze:
		if envelope.Heze == nil || envelope.Heze.ExecutionRequests == nil {
			return nil
		}

		return envelope.Heze.ExecutionRequests
	case spec.DataVersionIzar:
		if envelope.Izar == nil || envelope.Izar.ExecutionRequests == nil {
			return nil
		}

		return envelope.Izar.ExecutionRequests
	case spec.DataVersionPQ:
		if envelope.PQ == nil || envelope.PQ.ExecutionRequests == nil {
			return nil
		}

		return envelope.PQ.ExecutionRequests
	default:
		return nil
	}
}

// newEPBSProposalData allocates and returns the proposal's container for its
// version and payload inclusion.
func newEPBSProposalData(proposal *api.VersionedEPBSProposal) any {
	if proposal.Version == spec.DataVersionPQ {
		if proposal.ExecutionPayloadIncluded {
			proposal.PQContents = &apiv1pq.BlockContents{}

			return proposal.PQContents
		}

		proposal.PQ = &pq.BeaconBlock{}

		return proposal.PQ
	}

	if proposal.Version == spec.DataVersionIzar {
		if proposal.ExecutionPayloadIncluded {
			proposal.IzarContents = &apiv1izar.BlockContents{}

			return proposal.IzarContents
		}

		proposal.Izar = &izar.BeaconBlock{}

		return proposal.Izar
	}

	if proposal.Version == spec.DataVersionHeze {
		if proposal.ExecutionPayloadIncluded {
			proposal.HezeContents = &apiv1heze.BlockContents{}

			return proposal.HezeContents
		}

		proposal.Heze = &heze.BeaconBlock{}

		return proposal.Heze
	}

	if proposal.ExecutionPayloadIncluded {
		proposal.GloasContents = &apiv1gloas.BlockContents{}

		return proposal.GloasContents
	}

	proposal.Gloas = &gloas.BeaconBlock{}

	return proposal.Gloas
}

// epbsProposalBody returns the body of a proposal's beacon block, or nil.
func epbsProposalBody(proposal *api.VersionedEPBSProposal) any {
	switch proposal.Version {
	case spec.DataVersionGloas:
		block := proposal.Gloas
		if proposal.ExecutionPayloadIncluded && proposal.GloasContents != nil {
			block = proposal.GloasContents.Block
		}

		if block == nil || block.Body == nil {
			return nil
		}

		return block.Body
	case spec.DataVersionHeze:
		block := proposal.Heze
		if proposal.ExecutionPayloadIncluded && proposal.HezeContents != nil {
			block = proposal.HezeContents.Block
		}

		if block == nil || block.Body == nil {
			return nil
		}

		return block.Body
	case spec.DataVersionIzar:
		block := proposal.Izar
		if proposal.ExecutionPayloadIncluded && proposal.IzarContents != nil {
			block = proposal.IzarContents.Block
		}

		if block == nil || block.Body == nil {
			return nil
		}

		return block.Body
	case spec.DataVersionPQ:
		block := proposal.PQ
		if proposal.ExecutionPayloadIncluded && proposal.PQContents != nil {
			block = proposal.PQContents.Block
		}

		if block == nil || block.Body == nil {
			return nil
		}

		return block.Body
	default:
		return nil
	}
}

// epbsProposalBidView is the fork-independent view of a proposal's bid.
type epbsProposalBidView struct {
	builderIndex          gloas.BuilderIndex
	value                 phase0.Gwei
	executionPayment      phase0.Gwei
	blockHash             phase0.Hash32
	parentBlockRoot       phase0.Root
	executionRequestsRoot phase0.Root
}

// epbsProposalBid returns the bid of a proposal's beacon block.
func epbsProposalBid(proposal *api.VersionedEPBSProposal) (*epbsProposalBidView, error) {
	errNoBid := errors.Join(errors.New("no execution payload bid in epbs proposal response"), client.ErrInconsistentResult)

	signedBid, err := proposal.SignedExecutionPayloadBid()
	if err != nil {
		return nil, errNoBid
	}

	switch signedBid.Version {
	case spec.DataVersionGloas:
		if signedBid.Gloas == nil || signedBid.Gloas.Message == nil {
			return nil, errNoBid
		}

		bid := signedBid.Gloas.Message

		return &epbsProposalBidView{
			builderIndex:     bid.BuilderIndex,
			value:            bid.Value,
			executionPayment: bid.ExecutionPayment,
			blockHash:        bid.BlockHash,
			parentBlockRoot:  bid.ParentBlockRoot,

			executionRequestsRoot: bid.ExecutionRequestsRoot,
		}, nil
	case spec.DataVersionHeze:
		if signedBid.Heze == nil || signedBid.Heze.Message == nil {
			return nil, errNoBid
		}

		bid := signedBid.Heze.Message

		return &epbsProposalBidView{
			builderIndex:     bid.BuilderIndex,
			value:            bid.Value,
			executionPayment: bid.ExecutionPayment,
			blockHash:        bid.BlockHash,
			parentBlockRoot:  bid.ParentBlockRoot,

			executionRequestsRoot: bid.ExecutionRequestsRoot,
		}, nil
	case spec.DataVersionIzar:
		if signedBid.Izar == nil || signedBid.Izar.Message == nil {
			return nil, errNoBid
		}

		bid := signedBid.Izar.Message

		return &epbsProposalBidView{
			builderIndex:     bid.BuilderIndex,
			value:            bid.Value,
			executionPayment: bid.ExecutionPayment,
			blockHash:        bid.BlockHash,
			parentBlockRoot:  bid.ParentBlockRoot,

			executionRequestsRoot: bid.ExecutionRequestsRoot,
		}, nil
	case spec.DataVersionPQ:
		if signedBid.PQ == nil || signedBid.PQ.Message == nil {
			return nil, errNoBid
		}

		bid := signedBid.PQ.Message

		return &epbsProposalBidView{
			builderIndex:     bid.BuilderIndex,
			value:            bid.Value,
			executionPayment: bid.ExecutionPayment,
			blockHash:        bid.BlockHash,
			parentBlockRoot:  bid.ParentBlockRoot,

			executionRequestsRoot: bid.ExecutionRequestsRoot,
		}, nil
	default:
		return nil, errNoBid
	}
}
