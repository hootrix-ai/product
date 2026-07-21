package loop

// RoundState holds per-round Think streaming buffers (runtime.streamRoundState).
type RoundState struct {
	CotID                string
	CotStarted           bool
	GenerateReplyStarted bool
}

// LoopState tracks tool dedup and output budget across rounds (runtime.loopState).
type LoopState struct {
	Rounds int
}
