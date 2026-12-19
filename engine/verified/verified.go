// Package verified groups GroundKV's formally verified engine/core.Core
// implementations:
//   - engine/verified/dafny: Dafny-verified Go codegen (generated/ subpackage)
//   - engine/verified/lean:  go2lean-verified native Go + Lean 4 proofs (impl/ subpackage)
//   - engine/verified/gobra: Gobra comment-annotated native Go (impl/ subpackage)
package verified

import (
	"github.com/flaneur2020/groundkv/engine"
	"github.com/flaneur2020/groundkv/engine/core"
	"github.com/flaneur2020/groundkv/engine/verified/dafny"
	"github.com/flaneur2020/groundkv/engine/verified/gobra"
	"github.com/flaneur2020/groundkv/engine/verified/lean"
)

// NewDafnyCore returns the Dafny-verified core.Core implementation.
func NewDafnyCore() core.Core { return dafny.NewCore() }

// OpenDafny opens or initializes a GroundKV database backed by the Dafny-verified Core.
func OpenDafny(path string, opts *engine.Options) (*engine.DB, error) {
	return dafny.Open(path, opts)
}

// OpenDafnyStorage opens or initializes a GroundKV database on st backed by the Dafny-verified Core.
func OpenDafnyStorage(st engine.Storage, opts *engine.Options) (*engine.DB, error) {
	return dafny.OpenStorage(st, opts)
}

// NewLeanCore returns the go2lean-verified core.Core implementation.
func NewLeanCore() core.Core { return lean.NewCore() }

// OpenLean opens or initializes a GroundKV database backed by the Lean-verified Core.
func OpenLean(path string, opts *engine.Options) (*engine.DB, error) {
	return lean.Open(path, opts)
}

// OpenLeanStorage opens or initializes a GroundKV database on st backed by the Lean-verified Core.
func OpenLeanStorage(st engine.Storage, opts *engine.Options) (*engine.DB, error) {
	return lean.OpenStorage(st, opts)
}

// NewGobraCore returns the Gobra-verified core.Core implementation.
func NewGobraCore() core.Core { return gobra.NewCore() }

// OpenGobra opens or initializes a GroundKV database backed by the Gobra-verified Core.
func OpenGobra(path string, opts *engine.Options) (*engine.DB, error) {
	return gobra.Open(path, opts)
}

// OpenGobraStorage opens or initializes a GroundKV database on st backed by the Gobra-verified Core.
func OpenGobraStorage(st engine.Storage, opts *engine.Options) (*engine.DB, error) {
	return gobra.OpenStorage(st, opts)
}
