package kernel

// SelectRecoveredMeta chooses the valid dual-meta superblock with the highest
// TxID, returning ErrCodeCorruptedMeta if both slots are invalid.
//
//lean:ensures (ok0 || ok1) == (result1 == ErrCodeOK)
//lean:ensures (!ok0 && !ok1) ==> result1 == ErrCodeCorruptedMeta
//lean:ensures (ok0 && ok1 && meta0.TxID >= meta1.TxID) ==> result0 == meta0
//lean:ensures (ok0 && ok1 && meta1.TxID > meta0.TxID) ==> result0 == meta1
//lean:ensures (ok0 && !ok1) ==> result0 == meta0
//lean:ensures (!ok0 && ok1) ==> result0 == meta1
func SelectRecoveredMeta(meta0 MetaBlock, ok0 bool, meta1 MetaBlock, ok1 bool) (MetaBlock, int) {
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
// from any active phase back to commitPhaseIdle).
//
//lean:ensures (current == commitPhaseIdle && next == commitPhaseActive) ==> result
//lean:ensures (current == commitPhaseActive && next == commitPhaseDataWritten) ==> result
//lean:ensures (current == commitPhaseDataWritten && next == commitPhaseDataSynced) ==> result
//lean:ensures (current == commitPhaseDataSynced && next == commitPhaseMetaWritten) ==> result
//lean:ensures (current == commitPhaseMetaWritten && next == commitPhaseIdle) ==> result
//lean:ensures (current != commitPhaseIdle && next == commitPhaseIdle) ==> result
//lean:ensures (current == commitPhaseIdle && next != commitPhaseActive) ==> !result
func ValidNextPhase(current, next uint8) bool {
	if current == commitPhaseIdle && next == commitPhaseActive {
		return true
	}
	if current == commitPhaseActive && next == commitPhaseDataWritten {
		return true
	}
	if current == commitPhaseDataWritten && next == commitPhaseDataSynced {
		return true
	}
	if current == commitPhaseDataSynced && next == commitPhaseMetaWritten {
		return true
	}
	if current == commitPhaseMetaWritten && next == commitPhaseIdle {
		return true
	}
	if current != commitPhaseIdle && next == commitPhaseIdle {
		return true
	}
	return false
}
