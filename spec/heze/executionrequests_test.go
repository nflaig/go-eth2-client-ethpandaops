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

package heze_test

import (
	"encoding/hex"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

func TestPQRegistrationRequestRoots(t *testing.T) {
	validator := &heze.ValidatorPQRegistrationRequest{
		SourceAddress:   bellatrix.ExecutionAddress{0x14},
		ValidatorPubkey: phase0.BLSPubKey{0x15},
		PQData:          heze.ValidatorPQData{0x16},
	}
	builder := &heze.BuilderPQRegistrationRequest{
		SourceAddress: bellatrix.ExecutionAddress{0x17},
		BuilderPubkey: phase0.BLSPubKey{0x18},
		PQData:        phase0.Root{0x19},
	}

	// These roots were computed with the SSZ types in Lodestar's hegota-devnet-0 image.
	validatorRoot, err := validator.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, "8750d44b901d2498d29857721b4befc2bf6a6a54049add69dad1ecb2b6478499", hex.EncodeToString(validatorRoot[:]))

	builderRoot, err := builder.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, "61100a125c9e383bee7fa5470aee20bc45809c12f70368f3d868bceb682cf544", hex.EncodeToString(builderRoot[:]))
}
