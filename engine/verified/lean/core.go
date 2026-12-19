package lean

import (
	"github.com/flaneur2020/groundkv/engine"
	"github.com/flaneur2020/groundkv/engine/core"
	"github.com/flaneur2020/groundkv/engine/verified/lean/impl"
)

type leanCore struct{}

var (
	_ core.Core = leanCore{}

	defaultLeanCore core.Core = leanCore{}
)

// NewCore returns GroundKV's go2lean-verified native-Go core.Core.
func NewCore() core.Core { return defaultLeanCore }

// Open opens or initializes a GroundKV database backed by the Lean-verified Core.
func Open(path string, opts *engine.Options) (*engine.DB, error) {
	return engine.Open(path, withLeanCore(opts))
}

// OpenStorage opens or initializes a GroundKV database on st backed by the Lean-verified Core.
func OpenStorage(st engine.Storage, opts *engine.Options) (*engine.DB, error) {
	return engine.OpenStorage(st, withLeanCore(opts))
}

func withLeanCore(opts *engine.Options) *engine.Options {
	var cfg engine.Options
	if opts != nil {
		cfg = *opts
	}
	cfg.Core = defaultLeanCore
	return &cfg
}

func leanErrFromCode(code int) error {
	switch code {
	case impl.ErrCodeOK:
		return nil
	case impl.ErrCodeCorruptedMeta:
		return core.ErrCorruptedMeta
	case impl.ErrCodeCorruptedPage:
		return core.ErrCorruptedPage
	case impl.ErrCodeValueTooLarge:
		return core.ErrValueTooLarge
	case impl.ErrCodeKeyTooLarge:
		return core.ErrKeyTooLarge
	default:
		return core.ErrCorruptedPage
	}
}

func toLeanHeader(h core.PageHeader) impl.Header {
	return impl.Header{
		PGID:     uint64(h.PGID),
		Flags:    h.Flags,
		Count:    h.Count,
		Checksum: h.Checksum,
		TxID:     h.TxID,
	}
}

func fromLeanHeader(h impl.Header) core.PageHeader {
	return core.PageHeader{
		PGID:     core.PageID(h.PGID),
		Flags:    h.Flags,
		Count:    h.Count,
		Checksum: h.Checksum,
		TxID:     h.TxID,
	}
}

func toLeanMetaBlock(m core.Meta) impl.MetaBlock {
	return impl.MetaBlock{
		Magic:     m.Magic,
		Version:   m.Version,
		PageSize:  m.PageSize,
		Root:      uint64(m.Root),
		HighWater: uint64(m.HighWater),
		TxID:      m.TxID,
		Freelist:  uint64(m.Freelist),
	}
}

func fromLeanMetaBlock(m impl.MetaBlock) core.Meta {
	return core.Meta{
		Magic:     m.Magic,
		Version:   m.Version,
		PageSize:  m.PageSize,
		Root:      core.PageID(m.Root),
		HighWater: core.PageID(m.HighWater),
		TxID:      m.TxID,
		Freelist:  core.PageID(m.Freelist),
	}
}

func toLeanLeafItems(entries []core.LeafEntry) []impl.LeafItem {
	out := make([]impl.LeafItem, len(entries))
	for i, e := range entries {
		out[i] = impl.LeafItem{Key: e.Key, Value: e.Value}
	}
	return out
}

func fromLeanLeafItems(items []impl.LeafItem) []core.LeafEntry {
	out := make([]core.LeafEntry, len(items))
	for i, e := range items {
		out[i] = core.LeafEntry{Key: e.Key, Value: e.Value}
	}
	return out
}

func toLeanBranchItems(entries []core.BranchEntry) []impl.BranchItem {
	out := make([]impl.BranchItem, len(entries))
	for i, e := range entries {
		out[i] = impl.BranchItem{Key: e.Key, Child: uint64(e.Child)}
	}
	return out
}

func fromLeanBranchItems(items []impl.BranchItem) []core.BranchEntry {
	out := make([]core.BranchEntry, len(items))
	for i, e := range items {
		out[i] = core.BranchEntry{Key: e.Key, Child: core.PageID(e.Child)}
	}
	return out
}

func toLeanUint64Slice(ids []core.PageID) []uint64 {
	out := make([]uint64, len(ids))
	for i, id := range ids {
		out[i] = uint64(id)
	}
	return out
}

func fromLeanUint64Slice(ids []uint64) []core.PageID {
	out := make([]core.PageID, len(ids))
	for i, id := range ids {
		out[i] = core.PageID(id)
	}
	return out
}

// --- core.Codec delegation ---

func (leanCore) EncodePageHeader(h core.PageHeader) []byte {
	return impl.EncodePageHeader(toLeanHeader(h))
}

func (leanCore) DecodePageHeader(buf []byte) (core.PageHeader, error) {
	h, code := impl.DecodePageHeader(buf)
	return fromLeanHeader(h), leanErrFromCode(code)
}

func (leanCore) MetaSlot(txid uint64) core.PageID {
	return core.PageID(impl.MetaSlot(txid))
}

func (leanCore) EncodeMetaPage(pageSize int, slot core.PageID, m core.Meta) ([]byte, error) {
	buf, code := impl.EncodeMetaPage(pageSize, uint64(slot), toLeanMetaBlock(m))
	return buf, leanErrFromCode(code)
}

func (leanCore) DecodeMetaPayload(buf []byte, slot core.PageID, h core.PageHeader) (core.Meta, error) {
	m, code := impl.DecodeMetaPayload(buf, uint64(slot), toLeanHeader(h))
	return fromLeanMetaBlock(m), leanErrFromCode(code)
}

func (leanCore) LeafEncodedSize(entries []core.LeafEntry) int {
	return impl.LeafEncodedSize(toLeanLeafItems(entries))
}

func (leanCore) EncodeLeafPage(pageSize int, pgid core.PageID, txid uint64, entries []core.LeafEntry) ([]byte, error) {
	buf, code := impl.EncodeLeafPage(pageSize, uint64(pgid), txid, toLeanLeafItems(entries))
	return buf, leanErrFromCode(code)
}

func (leanCore) DecodeLeafPage(buf []byte, h core.PageHeader) ([]core.LeafEntry, error) {
	items, code := impl.DecodeLeafPage(buf, toLeanHeader(h))
	return fromLeanLeafItems(items), leanErrFromCode(code)
}

func (leanCore) BranchEncodedSize(entries []core.BranchEntry) int {
	return impl.BranchEncodedSize(toLeanBranchItems(entries))
}

func (leanCore) EncodeBranchPage(pageSize int, pgid core.PageID, txid uint64, entries []core.BranchEntry) ([]byte, error) {
	buf, code := impl.EncodeBranchPage(pageSize, uint64(pgid), txid, toLeanBranchItems(entries))
	return buf, leanErrFromCode(code)
}

func (leanCore) DecodeBranchPage(buf []byte, h core.PageHeader) ([]core.BranchEntry, error) {
	items, code := impl.DecodeBranchPage(buf, toLeanHeader(h))
	return fromLeanBranchItems(items), leanErrFromCode(code)
}

func (leanCore) MaxFreelistIDsPerPage(pageSize int) int {
	return impl.MaxFreelistIDsPerPage(pageSize)
}

func (leanCore) EncodeFreelistPage(pageSize int, pgid core.PageID, txid uint64, next core.PageID, ids []core.PageID) ([]byte, error) {
	buf, code := impl.EncodeFreelistPage(pageSize, uint64(pgid), txid, uint64(next), toLeanUint64Slice(ids))
	return buf, leanErrFromCode(code)
}

func (leanCore) DecodeFreelistPage(buf []byte, h core.PageHeader) (core.PageID, []core.PageID, error) {
	next, ids, code := impl.DecodeFreelistPage(buf, toLeanHeader(h))
	return core.PageID(next), fromLeanUint64Slice(ids), leanErrFromCode(code)
}

// --- core.BTreeNode delegation ---

func (leanCore) LeafGet(entries []core.LeafEntry, key []byte) ([]byte, bool) {
	return impl.LeafGet(toLeanLeafItems(entries), key)
}

func (leanCore) LeafPut(entries []core.LeafEntry, key, value []byte) []core.LeafEntry {
	return fromLeanLeafItems(impl.LeafPut(toLeanLeafItems(entries), key, value))
}

func (leanCore) LeafDelete(entries []core.LeafEntry, key []byte) ([]core.LeafEntry, bool) {
	items, ok := impl.LeafDelete(toLeanLeafItems(entries), key)
	if !ok {
		return entries, false
	}
	return fromLeanLeafItems(items), true
}

func (leanCore) BranchChildIndex(entries []core.BranchEntry, key []byte) int {
	return impl.BranchChildIndex(toLeanBranchItems(entries), key)
}

func (leanCore) SplitLeafEntries(entries []core.LeafEntry, pageSize, maxKeys int) [][]core.LeafEntry {
	raw := impl.SplitLeafEntries(toLeanLeafItems(entries), pageSize, maxKeys)
	out := make([][]core.LeafEntry, len(raw))
	for i, ch := range raw {
		out[i] = fromLeanLeafItems(ch)
	}
	return out
}

func (leanCore) SplitBranchEntries(entries []core.BranchEntry, pageSize, maxKeys int) [][]core.BranchEntry {
	raw := impl.SplitBranchEntries(toLeanBranchItems(entries), pageSize, maxKeys)
	out := make([][]core.BranchEntry, len(raw))
	for i, ch := range raw {
		out[i] = fromLeanBranchItems(ch)
	}
	return out
}

// --- core.Freelist delegation ---

func (leanCore) ReleaseBound(currentTxID uint64, hasReader bool, minActiveReaderTxID uint64) uint64 {
	return impl.ReleaseBound(currentTxID, hasReader, minActiveReaderTxID)
}

func (leanCore) ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage int) int {
	return impl.ComputeFreelistPageCount(initialAllLen, freeCount, localFreeLen, perPage)
}

func (leanCore) NewFreelist() core.FreelistPool {
	return newLeanFreelistPool()
}

// --- core.Protocol delegation ---

func (leanCore) SelectRecoveredMeta(meta0 core.Meta, ok0 bool, meta1 core.Meta, ok1 bool) (core.Meta, error) {
	m, code := impl.SelectRecoveredMeta(toLeanMetaBlock(meta0), ok0, toLeanMetaBlock(meta1), ok1)
	return fromLeanMetaBlock(m), leanErrFromCode(code)
}

func (leanCore) ValidNextPhase(current, next core.CommitPhase) bool {
	return impl.ValidNextPhase(uint8(current), uint8(next))
}
