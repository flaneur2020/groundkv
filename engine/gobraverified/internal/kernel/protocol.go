package kernel

// SelectRecoveredMeta chooses the valid dual-meta superblock with the highest
// TxID, returning ErrCodeCorruptedMeta if both slots are invalid.
//
//@ ensures (ok0 || ok1) == (errCode == ErrCodeOK)
//@ ensures (!ok0 && !ok1) ==> errCode == ErrCodeCorruptedMeta
//@ ensures (ok0 && ok1 && meta0.TxID >= meta1.TxID) ==> res == meta0
//@ ensures (ok0 && ok1 && meta1.TxID > meta0.TxID) ==> res == meta1
//@ ensures (ok0 && !ok1) ==> res == meta0
//@ ensures (!ok0 && ok1) ==> res == meta1
//@ decreases
func SelectRecoveredMeta(meta0 MetaBlock, ok0 bool, meta1 MetaBlock, ok1 bool) (res MetaBlock, errCode int) {
	if ok0 && ok1 {
		if meta0.TxID >= meta1.TxID {
			return meta0, ErrCodeOK
		}
		return meta1, ErrCodeOK
	}
	if ok0 {
		return meta0, ErrCodeOK
	}
	if ok1 {
		return meta1, ErrCodeOK
	}
	return MetaBlock{}, ErrCodeCorruptedMeta
}

// ValidNextPhase checks whether transitioning from current to next is a legal
// step of GroundKV's 4-phase crash-safe commit protocol (including rollback
// from any active phase back to CommitPhaseIdle).
//
//@ ensures (current == CommitPhaseIdle && next == CommitPhaseActive) ==> ok
//@ ensures (current == CommitPhaseActive && next == CommitPhaseDataWritten) ==> ok
//@ ensures (current == CommitPhaseDataWritten && next == CommitPhaseDataSynced) ==> ok
//@ ensures (current == CommitPhaseDataSynced && next == CommitPhaseMetaWritten) ==> ok
//@ ensures (current == CommitPhaseMetaWritten && next == CommitPhaseIdle) ==> ok
//@ ensures (current != CommitPhaseIdle && next == CommitPhaseIdle) ==> ok
//@ ensures (current == CommitPhaseIdle && next != CommitPhaseActive) ==> !ok
//@ decreases
func ValidNextPhase(current, next uint8) (ok bool) {
	if current == CommitPhaseIdle && next == CommitPhaseActive {
		return true
	}
	if current == CommitPhaseActive && next == CommitPhaseDataWritten {
		return true
	}
	if current == CommitPhaseDataWritten && next == CommitPhaseDataSynced {
		return true
	}
	if current == CommitPhaseDataSynced && next == CommitPhaseMetaWritten {
		return true
	}
	if current == CommitPhaseMetaWritten && next == CommitPhaseIdle {
		return true
	}
	if current != CommitPhaseIdle && next == CommitPhaseIdle {
		return true
	}
	return false
}
