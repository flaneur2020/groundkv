package gobraverified

import (
	"github.com/flaneur2020/groundkv/engine/core"
	"github.com/flaneur2020/groundkv/engine/gobraverified/internal/kernel"
)

type pendingBucket struct {
	txid uint64
	ids  []uint64
}

// gobraFreelistPool implements core.FreelistPool using the Gobra-verified
// sorted-slice primitives kernel.InsertSortedPageID and kernel.PopLowestPageID.
type gobraFreelistPool struct {
	free    []uint64
	pending []pendingBucket
}

func newGobraFreelistPool() *gobraFreelistPool {
	return &gobraFreelistPool{}
}

func (fl *gobraFreelistPool) FreeCount() int {
	return len(fl.free)
}

func (fl *gobraFreelistPool) AddPending(txid uint64, ids []core.PageID) {
	if len(ids) == 0 {
		return
	}
	idx := -1
	for i, b := range fl.pending {
		if b.txid == txid {
			idx = i
			break
		}
	}
	var bucket []uint64
	if idx >= 0 {
		bucket = fl.pending[idx].ids
	}
	for _, id := range ids {
		bucket = kernel.InsertSortedPageID(bucket, uint64(id))
	}
	if len(bucket) == 0 {
		return
	}
	if idx >= 0 {
		fl.pending[idx].ids = bucket
		return
	}
	pos := len(fl.pending)
	for i, b := range fl.pending {
		if txid < b.txid {
			pos = i
			break
		}
	}
	fl.pending = append(fl.pending, pendingBucket{})
	copy(fl.pending[pos+1:], fl.pending[pos:])
	fl.pending[pos] = pendingBucket{txid: txid, ids: bucket}
}

func (fl *gobraFreelistPool) Release(maxSafeTxID uint64) {
	if len(fl.pending) == 0 {
		return
	}
	kept := fl.pending[:0]
	for _, b := range fl.pending {
		if b.txid <= maxSafeTxID {
			for _, id := range b.ids {
				fl.free = kernel.InsertSortedPageID(fl.free, id)
			}
		} else {
			kept = append(kept, b)
		}
	}
	fl.pending = kept
}

func (fl *gobraFreelistPool) Pop() (core.PageID, bool) {
	lowest, rest, ok := kernel.PopLowestPageID(fl.free)
	if !ok {
		return 0, false
	}
	fl.free = rest
	return core.PageID(lowest), true
}

func (fl *gobraFreelistPool) ReturnToFree(ids []core.PageID) {
	for _, id := range ids {
		fl.free = kernel.InsertSortedPageID(fl.free, uint64(id))
	}
}

func (fl *gobraFreelistPool) FreeIDs() []core.PageID {
	return fromUint64Slice(fl.free)
}

func (fl *gobraFreelistPool) PendingTxIDs() []uint64 {
	out := make([]uint64, 0, len(fl.pending))
	for _, b := range fl.pending {
		if len(b.ids) > 0 {
			out = append(out, b.txid)
		}
	}
	return out
}

func (fl *gobraFreelistPool) SnapshotAllIDs(extraIDs []core.PageID) []core.PageID {
	out := make([]uint64, len(fl.free))
	copy(out, fl.free)
	for _, b := range fl.pending {
		for _, id := range b.ids {
			out = kernel.InsertSortedPageID(out, id)
		}
	}
	for _, id := range extraIDs {
		out = kernel.InsertSortedPageID(out, uint64(id))
	}
	return fromUint64Slice(out)
}
