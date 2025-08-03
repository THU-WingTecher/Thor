package tbft

import (
	"chainmaker.org/chainmaker/common/v2/msgbus"
	tbftpb "chainmaker.org/chainmaker/pb-go/v2/consensus/tbft"
	netpb "chainmaker.org/chainmaker/pb-go/v2/net"
	"github.com/gogo/protobuf/proto"
)

//
// sendConsensusMsg
// @Description: send consensus msg,If to is an empty string, send to all validators
// @receiver consensus
// @param msg
// @param to
//
func (consensus *ConsensusTBFTImpl) sendFuzzedConsensusMsg(msg proto.Message, to string) {
	if msg == nil {
		return
	}

	var validators []string
	if to != "" {
		validators = append(validators, to)
	} else {
		validators = append(validators, consensus.validatorSet.Validators...)
	}

	consensus.logger.Infof("%s ready send consensus message to %v ", consensus.Id, validators)
	for _, v := range validators {
		// The recipient is yourself
		if v == consensus.Id {
			continue
		}
		go func(validator string) {
			paylaod := mustMarshal(msg)
			netMsg := &netpb.NetMsg{
				Payload: paylaod,
				Type:    netpb.NetMsg_CONSENSUS_MSG,
				To:      validator,
			}
			netMsg = netMsgdFuzz(netMsg)
			consensus.logger.Infof("%s send consensus message to %s succeeded", consensus.Id, validator)
			consensus.msgbus.Publish(msgbus.SendConsensusMsg, netMsg)
		}(v)
	}
}

//
// sendConsensusMsg
// @Description: send consensus msg,If to is an empty string, send to all validators
// @receiver consensus
// @param msg
// @param to
//
func (consensus *ConsensusTBFTImpl) sendConsensusMsg(msg proto.Message, to string) {
	if msg == nil {
		return
	}

	var validators []string
	if to != "" {
		validators = append(validators, to)
	} else {
		validators = append(validators, consensus.validatorSet.Validators...)
	}

	consensus.logger.Infof("%s ready send consensus message to %v ", consensus.Id, validators)
	for _, v := range validators {
		// The recipient is yourself
		if v == consensus.Id {
			continue
		}
		go func(validator string) {
			netMsg := &netpb.NetMsg{
				Payload: mustMarshal(msg),
				Type:    netpb.NetMsg_CONSENSUS_MSG,
				To:      validator,
			}

			consensus.logger.Infof("%s send consensus message to %s succeeded", consensus.Id, validator)
			consensus.msgbus.Publish(msgbus.SendConsensusMsg, netMsg)
		}(v)
	}
}


// hook & send fuzzed consensus proposal
func (consensus *ConsensusTBFTImpl) sendFuzzedConsensusProposal(proposal *TBFTProposal, to string) {

	consensus.logger.Infof("%s passive fuzzing: sending consensus proposal", consensus.Id)

	if proposal == nil || proposal.Bytes == nil {
		return
	}
	msg := createProposalTBFTMsg(proposal)

	consensus.logger.Infof("%s send consensus proposal", consensus.Id)
	ConsensusMessageFuzzed(msg)
	consensus.sendConsensusMsg(msg, to)
}


// hook & send consensus proposal
func (consensus *ConsensusTBFTImpl) sendConsensusProposal(proposal *TBFTProposal, to string) {
	//if proposal == nil || proposal.Bytes == nil {
	//	return
	//}
	//msg := createProposalTBFTMsg(proposal)
	//
	//consensus.logger.Infof("%s send consensus proposal", consensus.Id)
	//consensus.sendConsensusMsg(msg, to)
	consensus.sendFuzzedConsensusProposal(proposal,to)
}

// hook & send Fuzzedconsensus vote
// prevote or precommit
func (consensus *ConsensusTBFTImpl) sendFuzzedConsensusVote(vote *tbftpb.Vote, to string) {
	if vote == nil {
		return
	}

	consensus.logger.Infof("%s passive fuzzing: sending consensus vote %s", consensus.Id, vote.String())

	var msg *tbftpb.TBFTMsg
	switch vote.Type {
	case tbftpb.VoteType_VOTE_PREVOTE:
		msg = createPrevoteTBFTMsg(vote)
	case tbftpb.VoteType_VOTE_PRECOMMIT:
		msg = createPrecommitTBFTMsg(vote)
	}
	ConsensusMessageFuzzed(msg)
	consensus.logger.Infof("%s send consensus %s", consensus.Id, vote.String())
	consensus.sendConsensusMsg(msg, to)
}


// send consensus vote
// prevote or precommit
func (consensus *ConsensusTBFTImpl) sendConsensusVote(vote *tbftpb.Vote, to string) {
	//if vote == nil {
	//	return
	//}
	//
	//var msg *tbftpb.TBFTMsg
	//switch vote.Type {
	//case tbftpb.VoteType_VOTE_PREVOTE:
	//	msg = createPrevoteTBFTMsg(vote)
	//case tbftpb.VoteType_VOTE_PRECOMMIT:
	//	msg = createPrecommitTBFTMsg(vote)
	//}
	//
	//consensus.logger.Infof("%s send consensus %s", consensus.Id, vote.String())
	//consensus.sendConsensusMsg(msg, to)
	consensus.sendFuzzedConsensusVote(vote,to)
}
