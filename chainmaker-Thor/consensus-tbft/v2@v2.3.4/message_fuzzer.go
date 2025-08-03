package tbft

import (
	fuzzer "github.com/google/gofuzz"
	"math/rand"
	//"github.com/gogo/protobuf/proto"
	tbftpb "chainmaker.org/chainmaker/pb-go/v2/consensus/tbft"
	netpb "chainmaker.org/chainmaker/pb-go/v2/net"
)

func ConsensusMessageFuzzed(m *tbftpb.TBFTMsg) {
	switch m.Type {
	case tbftpb.TBFTMsgType_MSG_PROPOSE:
		//consensus.procPropose(msg.Msg.(*tbftpb.Proposal))
		AddProposeMsgSeeds(m)
		//ProposeMSGFuzz(m)
	case tbftpb.TBFTMsgType_MSG_PREVOTE:
		AddPrevoteMsgSeeds(m)
		PrevoteMSGFuzz(m)
		//consensus.procPrevote(msg.Msg.(*tbftpb.Vote))
	case tbftpb.TBFTMsgType_MSG_PRECOMMIT:
		AddPrecommitMsgSeeds(m)
		PreCommitMSGFuzz(m)
		//consensus.procPrecommit(msg.Msg.(*tbftpb.Vote))
	case tbftpb.TBFTMsgType_MSG_STATE:
		AddStateSeeds(m)
		//StateMSGFuzz(m)
		// Async is ok
		//go consensus.gossip.onRecvState(msg.Msg.(*tbftpb.GossipState))
	case tbftpb.TBFTMsgType_MSG_SEND_ROUND_QC:
		AddSend_RoundQCSeeds(m)
		Send_RoundQC_MSGFuzz(m)
		//consensus.procRoundQC(msg.Msg.(*tbftpb.RoundQC))
	case tbftpb.TBFTMsgType_MSG_FETCH_ROUNDQC:
		AddFetch_RoundQXSeeds(m)
		Fetch_RoundQC_MSGFuzz(m)
	}
}

func netMsgdFuzz(msg *netpb.NetMsg) *netpb.NetMsg {
	f := fuzzer.New().NilChance(0.1)
	//payload := msg.GetPayload()
	//msg_type := msg.GetType()

	//f.Fuzz(&msg.Type)
	probability := percentageRandom()

	if probability < 0.125 {
		msg.Type = 0
	}else if probability < 0.25{
		msg.Type = 1
	}else if probability < 0.375{
		msg.Type = 2
	}else if probability < 0.5{
		msg.Type = 3
	}else if probability < 0.625{
		msg.Type = 4
	}else if probability < 0.75{
		msg.Type = 5
	}else if probability < 0.825{
		msg.Type = 6
	}else {
		msg.Type = 7
	}
	f.Fuzz(&msg.Payload)
	f.Fuzz(&msg.To)
	return msg
}

func ProposeMSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()

	probability := percentageRandom()

	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}


	f.Fuzz(&m.Msg)

	//prePrepare.Seq = seqFuzz(prePrepare.Seq)

	//f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func PrevoteMSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()
	probability := percentageRandom()
	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}
	f.Fuzz(&m.Msg)

	//prePrepare.Seq = seqFuzz(prePrepare.Seq)

	//f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func PreCommitMSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()
	probability := percentageRandom()
	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}
	f.Fuzz(&m.Msg)
	//prePrepare := m.GetPrePrepare()
	//
	//f.Fuzz(&prePrepare.View)
	//
	//prePrepare.Seq = seqFuzz(prePrepare.Seq)
	//
	////f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func StateMSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()
	probability := percentageRandom()
	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}
	f.Fuzz(&m.Msg)
	//prePrepare := m.GetPrePrepare()
	//
	//f.Fuzz(&prePrepare.View)
	//
	//prePrepare.Seq = seqFuzz(prePrepare.Seq)
	//
	////f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func Send_RoundQC_MSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()
	probability := percentageRandom()
	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}
	f.Fuzz(&m.Msg)
	//prePrepare := m.GetPrePrepare()
	//
	//f.Fuzz(&prePrepare.View)
	//
	//prePrepare.Seq = seqFuzz(prePrepare.Seq)
	//
	////f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func FETCH_RoundQC_MSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()
	probability := percentageRandom()
	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}
	f.Fuzz(&m.Msg)
	//prePrepare := m.GetPrePrepare()
	//
	//f.Fuzz(&prePrepare.View)
	//
	//prePrepare.Seq = seqFuzz(prePrepare.Seq)
	//
	////f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func Fetch_RoundQC_MSGFuzz(m *tbftpb.TBFTMsg) *tbftpb.TBFTMsg {
	f := fuzzer.New().NilChance(0.1)
	//msg := m.GetMsg()
	probability := percentageRandom()
	if probability < 0.16 {
		m.Type = 0
	}else if probability < 0.33{
		m.Type = 1
	}else if probability < 0.48{
		m.Type = 2
	}else if probability < 0.66{
		m.Type = 3
	}else if probability < 0.82{
		m.Type = 4
	}else if probability < 1{
		m.Type = 5
	}
	f.Fuzz(&m.Msg)
	//prePrepare := m.GetPrePrepare()
	//
	//f.Fuzz(&prePrepare.View)
	//
	//prePrepare.Seq = seqFuzz(prePrepare.Seq)
	//
	////f.Fuzz(prePrepare.PrevCommitSignatures)
	//f.Fuzz(prePrepare.Proposal)
	return m
}

func percentageRandom() float64 {
	return rand.Float64()
}
