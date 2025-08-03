package tbft

import (
	"chainmaker.org/chainmaker/protocol/v2"
	tbftpb "chainmaker.org/chainmaker/pb-go/v2/consensus/tbft"
	"math/rand"
	"time"
)
type TBFTMsgType int32


type ProtocolFuzzer struct {
	consensus        *ConsensusTBFTImpl
	Logger           protocol.Logger
}

func NewProtocolFuzzer (cons *ConsensusTBFTImpl, logger protocol.Logger) *ProtocolFuzzer {

	pf := &ProtocolFuzzer{
		consensus: cons,
		Logger: logger,
	}
	return pf
}

// for fuzz seeds
var ProposeMsgSeeds []*tbftpb.TBFTMsg
var PrevoteMsgSeeds []*tbftpb.TBFTMsg
var PreCommitMsgSeeds []*tbftpb.TBFTMsg
var StateSeeds []*tbftpb.TBFTMsg
var Send_RoundQCSeeds []*tbftpb.TBFTMsg
var FETCH_ROUNDQCSeeds []*tbftpb.TBFTMsg


func AddProposeMsgSeeds (m *tbftpb.TBFTMsg){
	ProposeMsgSeeds = append(ProposeMsgSeeds, m)
}

func AddPrevoteMsgSeeds ( m *tbftpb.TBFTMsg) {
	PrevoteMsgSeeds = append(PrevoteMsgSeeds, m)
}

func AddPrecommitMsgSeeds ( m *tbftpb.TBFTMsg) {
	PreCommitMsgSeeds = append(PreCommitMsgSeeds, m)
}

func AddStateSeeds ( m *tbftpb.TBFTMsg) {
	StateSeeds = append(StateSeeds, m)
}

func AddSend_RoundQCSeeds ( m *tbftpb.TBFTMsg) {
	Send_RoundQCSeeds = append(Send_RoundQCSeeds, m)
}

func AddFetch_RoundQXSeeds ( m *tbftpb.TBFTMsg) {
	FETCH_ROUNDQCSeeds = append(FETCH_ROUNDQCSeeds, m)
}

//主动发包流程
func (pf *ProtocolFuzzer) RunFuzz(){

	time.Sleep(time.Duration(60)*time.Second)
	pf.Logger.Errorf("Begin running consensus message fuzzing process!!!!!")

	// fuzzing loop
	for {
		msg := pf.ProtocolFuzz()
		pf.Logger.Errorf("Is next fuzzed message is nil? %b", (msg==nil))
		if msg != nil {
			pf.BroadcastConsensusFuzz(msg)
		}
		time.Sleep(time.Duration(5)*time.Second) //控制主动发包速率
	}
}


func getNextType() tbftpb.TBFTMsgType{
	rand.Seed(time.Now().Unix())
	return tbftpb.TBFTMsgType(rand.Intn(5))
}

func getNextMsgSeed(seeds []*tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	if len(seeds) == 0{
		return nil
	}else{
		return seeds[rand.Intn(len(seeds))]
	}
}

// TODO every receiver always get the same message
func (pf *ProtocolFuzzer) BroadcastConsensusFuzz(msg *tbftpb.TBFTMsg) {

	probability := percentageRandom()

	pf.Logger.Infof("Start positive fuzzing: broadcastConsensusFuzz, probability is: %f", probability)

	if probability < 0.7 {

		//1. first strategy: send to all nodes
		for _, to := range pf.consensus.validatorSet.Validators {
			pf.consensus.sendFuzzedConsensusMsg(msg,to)
			//c.Comm.SendConsensus(node, msg)
		}

	} else if probability < 0.85 {

		//2. second strategy: send to half nodes
		for i, to := range pf.consensus.validatorSet.Validators {
			// TODO should randomly choose nodes
			if i < 6 {
				continue
			}
			//c.Comm.SendConsensus(node, msg)
			pf.consensus.sendFuzzedConsensusMsg(msg,to)
		}

	} else {

		//3. third strategy: send to 1/3 nodes
		for i, to := range pf.consensus.validatorSet.Validators {
			// TODO should randomly choose nodes
			if i < 8 {
				continue
			}
			pf.consensus.sendFuzzedConsensusMsg(msg,to)
		}
	}
}

func (pf *ProtocolFuzzer) ProtocolFuzz() *tbftpb.TBFTMsg {
	var msg *tbftpb.TBFTMsg

	nextType:=getNextType()
	pf.Logger.Errorf("next type is %s", (nextType))
	switch nextType {
	case tbftpb.TBFTMsgType_MSG_PROPOSE:
		msg=getNextMsgSeed(ProposeMsgSeeds)
		if msg == nil {
			return nil
		}
		ProposeMsgSeeds = append(ProposeMsgSeeds, ProposeMSGFuzz(msg))

	case tbftpb.TBFTMsgType_MSG_PREVOTE:
		msg=getNextMsgSeed(PrevoteMsgSeeds)
		if msg == nil {
			return nil
		}
		PrevoteMsgSeeds = append(PrevoteMsgSeeds, PrevoteMSGFuzz(msg))

	case tbftpb.TBFTMsgType_MSG_PRECOMMIT:
		msg=getNextMsgSeed(PreCommitMsgSeeds)
		if msg == nil {
			return nil
		}
		PreCommitMsgSeeds = append(PreCommitMsgSeeds, PreCommitMSGFuzz(msg))

	case tbftpb.TBFTMsgType_MSG_STATE:
		msg=getNextMsgSeed(StateSeeds)
		if msg == nil {
			return nil
		}
		StateSeeds = append(StateSeeds, StateMSGFuzz(msg))

	case tbftpb.TBFTMsgType_MSG_SEND_ROUND_QC:
		msg=getNextMsgSeed(Send_RoundQCSeeds)
		if msg == nil {
			return nil
		}
		Send_RoundQCSeeds = append(Send_RoundQCSeeds, Send_RoundQC_MSGFuzz(msg))

	case tbftpb.TBFTMsgType_MSG_FETCH_ROUNDQC:
		msg=getNextMsgSeed(FETCH_ROUNDQCSeeds)
		if msg == nil {
			return nil
		}
		FETCH_ROUNDQCSeeds = append(FETCH_ROUNDQCSeeds, FETCH_RoundQC_MSGFuzz(msg))
	}
	return msg
}
