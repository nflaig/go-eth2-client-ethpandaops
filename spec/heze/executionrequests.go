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
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// ValidatorPQData is the 64-byte value committed by a validator's registration.
type ValidatorPQData [64]byte

func (d ValidatorPQData) MarshalText() ([]byte, error) {
	return []byte("0x" + hex.EncodeToString(d[:])), nil
}

func (d *ValidatorPQData) UnmarshalText(text []byte) error {
	encoded, ok := strings.CutPrefix(string(text), "0x")
	if !ok || len(encoded) != hex.EncodedLen(len(d)) {
		return fmt.Errorf("invalid validator PQ data encoding")
	}

	_, err := hex.Decode(d[:], []byte(encoded))
	return err
}

// ValidatorPQRegistrationRequest is an execution-layer validator PQ registration request.
type ValidatorPQRegistrationRequest struct {
	SourceAddress   bellatrix.ExecutionAddress `ssz-index:"0" json:"source_address" yaml:"source_address"`
	ValidatorPubkey phase0.BLSPubKey           `ssz-index:"1" json:"validator_pubkey" yaml:"validator_pubkey"`
	PQData          ValidatorPQData            `ssz-index:"2" json:"pq_data" yaml:"pq_data"`
}

// BuilderPQRegistrationRequest is an execution-layer builder PQ registration request.
type BuilderPQRegistrationRequest struct {
	SourceAddress bellatrix.ExecutionAddress `ssz-index:"0" json:"source_address" yaml:"source_address"`
	BuilderPubkey phase0.BLSPubKey           `ssz-index:"1" json:"builder_pubkey" yaml:"builder_pubkey"`
	PQData        phase0.Root                `ssz-index:"2" json:"pq_data" yaml:"pq_data"`
}

// ValidatorPQRegistration is a validator registration recorded in the beacon state.
type ValidatorPQRegistration struct {
	ValidatorIndex phase0.ValidatorIndex `ssz-index:"0" json:"validator_index" yaml:"validator_index"`
	PQData         ValidatorPQData       `ssz-index:"1" json:"pq_data" yaml:"pq_data"`
}

// BuilderPQRegistration is a builder registration recorded in the beacon state.
type BuilderPQRegistration struct {
	BuilderPubkey phase0.BLSPubKey `ssz-index:"0" json:"builder_pubkey" yaml:"builder_pubkey"`
	PQData        phase0.Root      `ssz-index:"1" json:"pq_data" yaml:"pq_data"`
}

// ExecutionRequests represents execution-layer requests in Heze, including EIP-8483.
type ExecutionRequests struct {
	Deposits                 []*electra.DepositRequest         `ssz-index:"0" ssz-type:"progressive-list" json:"deposits" yaml:"deposits"`
	Withdrawals              []*electra.WithdrawalRequest      `ssz-index:"1" ssz-type:"progressive-list" json:"withdrawals" yaml:"withdrawals"`
	Consolidations           []*electra.ConsolidationRequest   `ssz-index:"2" ssz-type:"progressive-list" json:"consolidations" yaml:"consolidations"`
	BuilderDeposits          []*gloas.BuilderDepositRequest    `ssz-index:"3" ssz-type:"progressive-list" json:"builder_deposits" yaml:"builder_deposits"`
	BuilderExits             []*gloas.BuilderExitRequest       `ssz-index:"4" ssz-type:"progressive-list" json:"builder_exits" yaml:"builder_exits"`
	ValidatorPQRegistrations []*ValidatorPQRegistrationRequest `ssz-index:"5" ssz-type:"progressive-list" ssz-max:"1024" json:"validator_pq_registrations" yaml:"validator_pq_registrations"`
	BuilderPQRegistrations   []*BuilderPQRegistrationRequest   `ssz-index:"6" ssz-type:"progressive-list" ssz-max:"1024" json:"builder_pq_registrations" yaml:"builder_pq_registrations"`
}

func (e *ExecutionRequests) String() string {
	data, err := yaml.Marshal(e)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
