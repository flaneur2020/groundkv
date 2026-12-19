package leanverified_test

import (
	"bytes"
	"fmt"
	"math/rand"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/flaneur2020/groundkv/engine"
	"github.com/flaneur2020/groundkv/engine/leanverified"
	"github.com/flaneur2020/groundkv/engine/verified"
)

func TestLeanVerifiedBasicCRUDAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lean.db")
	opts := &engine.Options{
		PageSize:       256,
		MaxLeafKeys:    3,
		MaxBranchKeys:  3,
		MaxFreelistIDs: 3,
	}

	db, err := leanverified.Open(path, opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	expected := make(map[string]string)
	for i := 0; i < 60; i++ {
		k := fmt.Sprintf("k%03d", i)
		v := fmt.Sprintf("val-%03d", i)
		if err := db.Put([]byte(k), []byte(v)); err != nil {
			t.Fatalf("Put %s: %v", k, err)
		}
		expected[k] = v
	}
	for i := 0; i < 60; i += 2 {
		k := fmt.Sprintf("k%03d", i)
		if i%4 == 0 {
			if err := db.Delete([]byte(k)); err != nil {
				t.Fatalf("Delete %s: %v", k, err)
			}
			delete(expected, k)
		} else {
			v := fmt.Sprintf("upd-%03d", i)
			if err := db.Put([]byte(k), []byte(v)); err != nil {
				t.Fatalf("Update %s: %v", k, err)
			}
			expected[k] = v
		}
	}
	if err := db.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	db2, err := leanverified.Open(path, nil)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer db2.Close()

	if err := db2.Validate(); err != nil {
		t.Fatalf("Validate after reopen: %v", err)
	}
	var got map[string]string
	if err := db2.View(func(tx *engine.Tx) error {
		var allErr error
		got, allErr = tx.All()
		return allErr
	}); err != nil {
		t.Fatalf("All: %v", err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("reopened map mismatch: got %d keys, want %d keys", len(got), len(expected))
	}
}

// TestThreeWayCrossKernelDifferentialAndInterop verifies that GoCore,
// Dafny verified.NewCore(), and go2lean leanverified.NewCore() produce
// bit-identical Meta, FreelistState, KV state, and bidirectional on-disk files.
func TestThreeWayCrossKernelDifferentialAndInterop(t *testing.T) {
	rng := rand.New(rand.NewSource(1337))
	opts := &engine.Options{
		PageSize:       256,
		MaxLeafKeys:    3,
		MaxBranchKeys:  3,
		MaxFreelistIDs: 3,
	}

	goDB, err := engine.OpenStorage(engine.NewMemStorage(), opts)
	if err != nil {
		t.Fatalf("engine.OpenStorage: %v", err)
	}
	defer goDB.Close()

	dafnyDB, err := verified.OpenStorage(engine.NewMemStorage(), opts)
	if err != nil {
		t.Fatalf("verified.OpenStorage: %v", err)
	}
	defer dafnyDB.Close()

	leanDB, err := leanverified.OpenStorage(engine.NewMemStorage(), opts)
	if err != nil {
		t.Fatalf("leanverified.OpenStorage: %v", err)
	}
	defer leanDB.Close()

	ref := make(map[string]string)

	for step := 0; step < 250; step++ {
		k := fmt.Sprintf("key-%02d", rng.Intn(35))
		switch rng.Intn(3) {
		case 0, 1:
			vLen := 1 + rng.Intn(90)
			val := bytes.Repeat([]byte{byte('a' + rng.Intn(26))}, vLen)
			e1 := goDB.Put([]byte(k), val)
			e2 := dafnyDB.Put([]byte(k), val)
			e3 := leanDB.Put([]byte(k), val)
			if (e1 == nil) != (e2 == nil) || (e1 == nil) != (e3 == nil) {
				t.Fatalf("step %d Put error mismatch: go=%v dafny=%v lean=%v", step, e1, e2, e3)
			}
			if e1 == nil {
				ref[k] = string(val)
			}
		case 2:
			e1 := goDB.Delete([]byte(k))
			e2 := dafnyDB.Delete([]byte(k))
			e3 := leanDB.Delete([]byte(k))
			if (e1 == nil) != (e2 == nil) || (e1 == nil) != (e3 == nil) {
				t.Fatalf("step %d Delete error mismatch: go=%v dafny=%v lean=%v", step, e1, e2, e3)
			}
			if e1 == nil {
				delete(ref, k)
			}
		}

		if step%25 == 0 || step == 249 {
			for name, db := range map[string]*engine.DB{"go": goDB, "dafny": dafnyDB, "lean": leanDB} {
				if err := db.Validate(); err != nil {
					t.Fatalf("step %d %s.Validate: %v", step, name, err)
				}
			}
			if goDB.Meta() != leanDB.Meta() || dafnyDB.Meta() != leanDB.Meta() {
				t.Fatalf("step %d Meta mismatch:\ngo:    %+v\ndafny: %+v\nlean:  %+v",
					step, goDB.Meta(), dafnyDB.Meta(), leanDB.Meta())
			}
			if !reflect.DeepEqual(goDB.FreelistState(), leanDB.FreelistState()) ||
				!reflect.DeepEqual(dafnyDB.FreelistState(), leanDB.FreelistState()) {
				t.Fatalf("step %d FreelistState mismatch:\ngo:    %+v\ndafny: %+v\nlean:  %+v",
					step, goDB.FreelistState(), dafnyDB.FreelistState(), leanDB.FreelistState())
			}
			var leanAll map[string]string
			_ = leanDB.View(func(tx *engine.Tx) error { leanAll, err = tx.All(); return err })
			if !reflect.DeepEqual(leanAll, ref) {
				t.Fatalf("step %d lean KV map mismatch", step)
			}
		}
	}

	// Tri-directional on-disk interop: leanverified -> engine -> verified -> leanverified
	interopPath := filepath.Join(t.TempDir(), "tri-interop.db")
	ldb, err := leanverified.Open(interopPath, opts)
	if err != nil {
		t.Fatalf("leanverified.Open: %v", err)
	}
	for k, v := range ref {
		if err := ldb.Put([]byte(k), []byte(v)); err != nil {
			t.Fatalf("ldb.Put %s: %v", k, err)
		}
	}
	_ = ldb.Close()

	edb, err := engine.Open(interopPath, nil)
	if err != nil {
		t.Fatalf("engine.Open on lean.db: %v", err)
	}
	if err := edb.Validate(); err != nil {
		t.Fatalf("engine.Validate: %v", err)
	}
	if err := edb.Put([]byte("from-go"), []byte("hello-lean")); err != nil {
		t.Fatalf("edb.Put: %v", err)
	}
	ref["from-go"] = "hello-lean"
	_ = edb.Close()

	vdb, err := verified.Open(interopPath, nil)
	if err != nil {
		t.Fatalf("verified.Open: %v", err)
	}
	if err := vdb.Validate(); err != nil {
		t.Fatalf("verified.Validate: %v", err)
	}
	if err := vdb.Put([]byte("from-dafny"), []byte("hello-lean")); err != nil {
		t.Fatalf("vdb.Put: %v", err)
	}
	ref["from-dafny"] = "hello-lean"
	_ = vdb.Close()

	ldb2, err := leanverified.Open(interopPath, nil)
	if err != nil {
		t.Fatalf("leanverified.Open final: %v", err)
	}
	defer ldb2.Close()
	if err := ldb2.Validate(); err != nil {
		t.Fatalf("leanverified.Validate final: %v", err)
	}
	var finalAll map[string]string
	_ = ldb2.View(func(tx *engine.Tx) error { finalAll, err = tx.All(); return err })
	if !reflect.DeepEqual(finalAll, ref) {
		t.Fatalf("tri-interop final KV map mismatch")
	}
}

func TestLeanVerifiedConcurrentReadersAndWriterRace(t *testing.T) {
	db, err := leanverified.OpenStorage(engine.NewMemStorage(), &engine.Options{
		PageSize: 256, MaxLeafKeys: 3, MaxBranchKeys: 3,
	})
	if err != nil {
		t.Fatalf("OpenStorage: %v", err)
	}
	for i := 0; i < 10; i++ {
		if err := db.Put([]byte(fmt.Sprintf("k%d", i)), []byte("init")); err != nil {
			t.Fatalf("seed Put: %v", err)
		}
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})
	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_ = db.View(func(tx *engine.Tx) error {
						_, _ = tx.All()
						return nil
					})
				}
			}
		}()
	}
	for w := 0; w < 30; w++ {
		if err := db.Put([]byte(fmt.Sprintf("k%d", w%10)), []byte(fmt.Sprintf("v%d", w))); err != nil {
			t.Fatalf("Put %d: %v", w, err)
		}
	}
	close(stop)
	wg.Wait()
	if err := db.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	_ = db.Close()
}
