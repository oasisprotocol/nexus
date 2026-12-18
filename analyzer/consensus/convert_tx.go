// Package consensus implements an analyzer for the consensus layer.
package consensus

import (
	"github.com/oasisprotocol/oasis-core/go/common/cbor"
	"github.com/oasisprotocol/oasis-core/go/common/entity"

	beaconCobalt "github.com/oasisprotocol/nexus/coreapi/v21.1.1/beacon/api"
	governanceCobalt "github.com/oasisprotocol/nexus/coreapi/v21.1.1/governance/api"
	keymanagerCobalt "github.com/oasisprotocol/nexus/coreapi/v21.1.1/keymanager/api"
	registryCobalt "github.com/oasisprotocol/nexus/coreapi/v21.1.1/registry/api"
	roothashCobalt "github.com/oasisprotocol/nexus/coreapi/v21.1.1/roothash/api"
	stakingCobalt "github.com/oasisprotocol/nexus/coreapi/v21.1.1/staking/api"

	beacon "github.com/oasisprotocol/nexus/coreapi/v22.2.11/beacon/api"
	"github.com/oasisprotocol/nexus/coreapi/v22.2.11/common/node"
	governance "github.com/oasisprotocol/nexus/coreapi/v22.2.11/governance/api"
	keymanager "github.com/oasisprotocol/nexus/coreapi/v22.2.11/keymanager/api"
	registry "github.com/oasisprotocol/nexus/coreapi/v22.2.11/registry/api"
	roothash "github.com/oasisprotocol/nexus/coreapi/v22.2.11/roothash/api"
	staking "github.com/oasisprotocol/nexus/coreapi/v22.2.11/staking/api"

	beaconEden "github.com/oasisprotocol/nexus/coreapi/v24.0/beacon/api"
	consensusEden "github.com/oasisprotocol/nexus/coreapi/v24.0/consensus/api"
	governanceEden "github.com/oasisprotocol/nexus/coreapi/v24.0/governance/api"
	keymanagerChurpEden "github.com/oasisprotocol/nexus/coreapi/v24.0/keymanager/churp"
	keymanagerSecretsEden "github.com/oasisprotocol/nexus/coreapi/v24.0/keymanager/secrets"
	registryEden "github.com/oasisprotocol/nexus/coreapi/v24.0/registry/api"
	roothashEden "github.com/oasisprotocol/nexus/coreapi/v24.0/roothash/api"
	stakingEden "github.com/oasisprotocol/nexus/coreapi/v24.0/staking/api"
	vaultEden "github.com/oasisprotocol/nexus/coreapi/v24.0/vault/api"
)

const (
	txMethodGovernanceSubmitProposal       = "governance.SubmitProposal"
	txMethodGovernanceCastVote             = "governance.CastVote"
	txMethodKeymanagerUpdatePolicy         = "keymanager.UpdatePolicy"
	txMethodRegistryRegisterEntity         = "registry.RegisterEntity"
	txMethodRegistryRegisterNode           = "registry.RegisterNode"
	txMethodRegistryUnfreezeNode           = "registry.UnfreezeNode"
	txMethodRegistryRegisterRuntime        = "registry.RegisterRuntime"
	txMethodRoothashExecutorCommit         = "roothash.ExecutorCommit"
	txMethodRoothashEvidence               = "roothash.Evidence"
	txMethodStakingTransfer                = "staking.Transfer"
	txMethodStakingBurn                    = "staking.Burn"
	txMethodStakingAddEscrow               = "staking.AddEscrow"
	txMethodStakingReclaimEscrow           = "staking.ReclaimEscrow"
	txMethodStakingAmendCommissionSchedule = "staking.AmendCommissionSchedule"
	txMethodStakingAllow                   = "staking.Allow"
	txMethodStakingWithdraw                = "staking.Withdraw"
)

var bodyTypeForTxMethodCobalt = map[string]interface{}{
	"beacon.PVSSCommit":                    beaconCobalt.PVSSCommit{},
	"beacon.PVSSReveal":                    beaconCobalt.PVSSReveal{},
	txMethodGovernanceSubmitProposal:       governanceCobalt.ProposalContent{},
	txMethodGovernanceCastVote:             governanceCobalt.ProposalVote{},
	txMethodKeymanagerUpdatePolicy:         keymanagerCobalt.SignedPolicySGX{},
	txMethodRegistryRegisterEntity:         entity.SignedEntity{},  // We didn't vendor the entity Cobalt package because it's identical
	txMethodRegistryRegisterNode:           node.MultiSignedNode{}, // We didn't vendor the node Cobalt package because it's identical
	txMethodRegistryUnfreezeNode:           registryCobalt.UnfreezeNode{},
	txMethodRegistryRegisterRuntime:        registryCobalt.Runtime{},
	txMethodRoothashExecutorCommit:         roothashCobalt.ExecutorCommit{},
	"roothash.ExecutorProposerTimeout":     roothashCobalt.ExecutorProposerTimeoutRequest{},
	txMethodRoothashEvidence:               roothashCobalt.Evidence{},
	txMethodStakingTransfer:                stakingCobalt.Transfer{},
	txMethodStakingBurn:                    stakingCobalt.Burn{},
	txMethodStakingAddEscrow:               stakingCobalt.Escrow{},
	txMethodStakingReclaimEscrow:           stakingCobalt.ReclaimEscrow{},
	txMethodStakingAmendCommissionSchedule: stakingCobalt.AmendCommissionSchedule{},
	txMethodStakingAllow:                   stakingCobalt.Allow{},
	txMethodStakingWithdraw:                stakingCobalt.Withdraw{},
}

var bodyTypeForTxMethodDamask = map[string]interface{}{
	"beacon.VRFProve":                      beacon.VRFProve{},
	txMethodGovernanceSubmitProposal:       governance.ProposalContent{},
	txMethodGovernanceCastVote:             governance.ProposalVote{},
	txMethodKeymanagerUpdatePolicy:         keymanager.SignedPolicySGX{},
	txMethodRegistryRegisterEntity:         entity.SignedEntity{}, // We didn't vendor the entityDamask package because it's identical
	"registry.DeregisterEntity":            registry.DeregisterEntity{},
	txMethodRegistryRegisterNode:           node.MultiSignedNode{}, // We didn't vendor the node Damask package because it's identical
	txMethodRegistryUnfreezeNode:           registry.UnfreezeNode{},
	txMethodRegistryRegisterRuntime:        registry.Runtime{},
	"registry.ProveFreshness":              registry.Runtime{}, // not sure when the proveFreshness tx body changed; so we keep the old one here.
	txMethodRoothashExecutorCommit:         roothash.ExecutorCommit{},
	"roothash.ExecutorProposerTimeout":     roothash.ExecutorProposerTimeoutRequest{},
	txMethodRoothashEvidence:               roothash.Evidence{},
	"roothash.SubmitMsg":                   roothash.SubmitMsg{},
	txMethodStakingTransfer:                staking.Transfer{},
	txMethodStakingBurn:                    staking.Burn{},
	txMethodStakingAddEscrow:               staking.Escrow{},
	txMethodStakingReclaimEscrow:           staking.ReclaimEscrow{},
	txMethodStakingAmendCommissionSchedule: staking.AmendCommissionSchedule{},
	txMethodStakingAllow:                   staking.Allow{},
	txMethodStakingWithdraw:                staking.Withdraw{},
}

var bodyTypeForTxMethodEden = map[string]interface{}{
	"beacon.VRFProve":                      beaconEden.VRFProve{},
	"consensus.Meta":                       consensusEden.BlockMetadata{},
	txMethodGovernanceSubmitProposal:       governanceEden.ProposalContent{},
	txMethodGovernanceCastVote:             governanceEden.ProposalVote{},
	"keymanager.PublishMasterSecret":       keymanagerSecretsEden.SignedEncryptedMasterSecret{},
	"keymanager.PublishEphemeralSecret":    keymanagerSecretsEden.SignedEncryptedEphemeralSecret{},
	txMethodKeymanagerUpdatePolicy:         keymanagerSecretsEden.SignedPolicySGX{},
	txMethodRegistryRegisterEntity:         entity.SignedEntity{},
	"registry.DeregisterEntity":            registryEden.DeregisterEntity{},
	txMethodRegistryRegisterNode:           node.MultiSignedNode{},
	txMethodRegistryUnfreezeNode:           registryEden.UnfreezeNode{},
	txMethodRegistryRegisterRuntime:        registryEden.Runtime{},
	"registry.ProveFreshness":              freshnessProofEden{},
	txMethodRoothashExecutorCommit:         roothashEden.ExecutorCommit{},
	txMethodRoothashEvidence:               roothashEden.Evidence{},
	"roothash.SubmitMsg":                   roothashEden.SubmitMsg{},
	txMethodStakingTransfer:                stakingEden.Transfer{},
	txMethodStakingBurn:                    stakingEden.Burn{},
	txMethodStakingAddEscrow:               stakingEden.Escrow{},
	txMethodStakingReclaimEscrow:           stakingEden.ReclaimEscrow{},
	txMethodStakingAmendCommissionSchedule: stakingEden.AmendCommissionSchedule{},
	txMethodStakingAllow:                   stakingEden.Allow{},
	txMethodStakingWithdraw:                stakingEden.Withdraw{},
	// Added in v24.0.
	"keymanager/churp.Apply":   keymanagerChurpEden.ApplicationRequest{},
	"keymanager/churp.Confirm": keymanagerChurpEden.ConfirmationRequest{},
	"keymanager/churp.Create":  keymanagerChurpEden.CreateRequest{},
	"keymanager/churp.Update":  keymanagerChurpEden.UpdateRequest{},
	"vault.AuthorizeAction":    vaultEden.AuthorizeAction{},
	"vault.CancelAction":       vaultEden.CancelAction{},
	"vault.Create":             vaultEden.Create{},
}

type freshnessProofEden struct {
	Blob []byte `json:"blob"`
}

func (f *freshnessProofEden) UnmarshalCBOR(data []byte) error {
	var blob []byte
	if err := cbor.Unmarshal(data, &blob); err != nil {
		return err
	}
	f.Blob = blob
	return nil
}
