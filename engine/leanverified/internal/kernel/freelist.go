package kernel

// ReleaseBound returns the highest freeTxID whose freed pages are safe to
// recycle without overwriting any page reachable from either dual-meta slot
// (currentTxID and currentTxID-1) or any open MVCC read snapshot.
//
//lean:ensures currentTxID == 0 ==> result == 0
//lean:ensures currentTxID > 0 ==> result < currentTxID
//lean:ensures hasReader ==> result <= minActiveReaderTxID
//lean:ensures currentTxID > 0 && (!hasReader || minActiveReaderTxID >= currentTxID-1) ==> result == currentTxID-1
//lean:ensures currentTxID > 0 && hasReader && minActiveReaderTxID < currentTxID-1 ==> result == minActiveReaderTxID
func ReleaseBound(currentTxID uint64, hasReader bool, minActiveReaderTxID uint64) uint64 {
	var bound uint64
	if currentTxID > 0 {
		bound = currentTxID - 1
	}
	if hasReader && minActiveReaderTxID < bound {
		bound = minActiveReaderTxID
	}
	return bound
}

// ComputeFreelistPageCount computes the exact minimum number of linked
// PageFlagFreelist pages required to persist all freed PageIDs in one pass,
// accounting for pages popped from free/localFree to store the chain itself.
//
//lean:requires initialAllLen >= 0 && freeCount >= 0 && localFreeLen >= 0 && perPage >= 3
//lean:requires initialAllLen <= 1000000000 && freeCount <= initialAllLen && localFreeLen <= 1000000000 && perPage <= 1000000000
//lean:ensures result >= 1
//lean:ensures result*perPage >= initialAllLen-freeCount
//lean:ensures result*perPage+result >= initialAllLen+localFreeLen
func ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage int) int {
	total := initialAllLen + localFreeLen
	nonReusable := initialAllLen - freeCount
	if nonReusable < 0 {
		nonReusable = 0
	}
	numPages := (total + perPage) / (perPage + 1)
	if nonReusable > 0 {
		minForNonReusable := (nonReusable + perPage - 1) / perPage
		if minForNonReusable > numPages {
			numPages = minForNonReusable
		}
	}
	if numPages < 1 {
		numPages = 1
	}
	return numPages
}

// InsertSortedPageID inserts id into a strictly ascending slice of valid
// PageIDs (>= 2), preserving strict ascending order and deduplicating.
//
//lean:requires len(sorted) <= 1000000
//lean:requires forall i, j int :: 0 <= i && i < j && j < len(sorted) ==> sorted[i] < sorted[j]
//lean:requires forall i int :: 0 <= i && i < len(sorted) ==> sorted[i] >= 2
//lean:ensures forall i, j int :: 0 <= i && i < j && j < len(result) ==> result[i] < result[j]
//lean:ensures forall i int :: 0 <= i && i < len(result) ==> result[i] >= 2
//lean:ensures len(result) <= len(sorted)+1
//lean:ensures id >= 2 ==> exists i int :: 0 <= i && i < len(result) && result[i] == id
func InsertSortedPageID(sorted []uint64, id uint64) []uint64 {
	out := make([]uint64, 0, len(sorted)+1)
	if id < 2 {
		//lean:invariant 0 <= i && i <= len(sorted)
		//lean:invariant len(out) == i
		//lean:invariant forall k int :: 0 <= k && k < i ==> out[k] == sorted[k]
		//lean:decreases len(sorted) - i
		for i := 0; i < len(sorted); i++ {
			out = append(out, sorted[i])
		}
		return out
	}

	inserted := false
	//lean:invariant 0 <= i && i <= len(sorted)
	//lean:invariant !inserted ==> len(out) == i
	//lean:invariant inserted ==> len(out) <= i+1
	//lean:invariant forall a, b int :: 0 <= a && a < b && b < len(out) ==> out[a] < out[b]
	//lean:invariant forall a int :: 0 <= a && a < len(out) ==> out[a] >= 2
	//lean:invariant !inserted ==> (forall a int :: 0 <= a && a < len(out) ==> out[a] < id)
	//lean:invariant inserted ==> (exists a int :: 0 <= a && a < len(out) && out[a] == id)
	//lean:invariant i < len(sorted) ==> (forall a int :: 0 <= a && a < len(out) ==> out[a] < sorted[i])
	//lean:decreases len(sorted) - i
	for i := 0; i < len(sorted); i++ {
		cur := sorted[i]
		if !inserted && id < cur {
			out = append(out, id)
			inserted = true
		} else if !inserted && id == cur {
			inserted = true
		}
		out = append(out, cur)
	}
	if !inserted {
		out = append(out, id)
	}
	return out
}

// PopLowestPageID removes and returns the smallest PageID from a strictly
// ascending slice of valid PageIDs.
//
//lean:requires len(sorted) <= 1000000
//lean:requires forall i, j int :: 0 <= i && i < j && j < len(sorted) ==> sorted[i] < sorted[j]
//lean:requires forall i int :: 0 <= i && i < len(sorted) ==> sorted[i] >= 2
//lean:ensures (len(sorted) == 0) == !result2
//lean:ensures result2 ==> result0 == sorted[0] && result0 >= 2
//lean:ensures result2 ==> len(result1) == len(sorted)-1
//lean:ensures forall i, j int :: 0 <= i && i < j && j < len(result1) ==> result1[i] < result1[j]
//lean:ensures forall i int :: 0 <= i && i < len(result1) ==> result1[i] >= 2
//lean:ensures result2 ==> (forall i int :: 0 <= i && i < len(result1) ==> result0 < result1[i])
func PopLowestPageID(sorted []uint64) (uint64, []uint64, bool) {
	if len(sorted) == 0 {
		return 0, nil, false
	}
	lowest := sorted[0]
	rest := make([]uint64, 0, len(sorted)-1)
	//lean:invariant 1 <= i && i <= len(sorted)
	//lean:invariant len(rest) == i-1
	//lean:invariant forall k int :: 0 <= k && k < len(rest) ==> rest[k] == sorted[k+1]
	//lean:decreases len(sorted) - i
	for i := 1; i < len(sorted); i++ {
		rest = append(rest, sorted[i])
	}
	return lowest, rest, true
}
