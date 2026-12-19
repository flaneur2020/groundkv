package gobraverified_test

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/flaneur2020/groundkv/engine"
	"github.com/flaneur2020/groundkv/engine/gobraverified"
	"github.com/flaneur2020/groundkv/engine/leanverified"
	"github.com/flaneur2020/groundkv/engine/verified"
)

func TestGobraVerifiedBasicCRUDAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gobra.db")
	opts := &engine.Options{
		PageSize:       512,
		MaxLeafKeys:    4,
		MaxBranchKeys:  4,
		MaxFreelistIDs: 3,
	}

	db, err := gobraverified.Open(path, opts)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	for i := 0; i < 40; i++ {
		if err := db.Put([]byte(fmt.Sprintf("k%03d", i)), []byte(fmt.Sprintf("v%03d", i))); err != nil {
			t.Fatalf("Put %d: %v", i, err)
		}
	}
	for i := 0; i < 40; i += 2 {
		if err := db.Delete([]byte(fmt.Sprintf("k%03d", i))); err != nil {
			t.Fatalf("Delete %d: %v", i, err)
		}
	}
	if err := db.Validate(); err != nil {
		t.Fatalf("Validate before close: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	db2, err := gobraverified.Open(path, opts)
	if err != nil {
		t.Fatalf("Reopen: %v", err)
	}
	defer db2.Close()
	if err := db2.Validate(); err != nil {
		t.Fatalf("Validate after reopen: %v", err)
	}
	for i := 0; i < 40; i++ {
		val, err := db2.Get([]byte(fmt.Sprintf("k%03d", i)))
		if i%2 == 0 {
			if err != engine.ErrNotFound {
				t.Fatalf("expected ErrNotFound for k%03d, got val=%q err=%v", i, val, err)
			}
		} else {
			want := fmt.Sprintf("v%03d", i)
			if err != nil || string(val) != want {
				t.Fatalf("Get k%03d: got (%q, %v), want (%q, nil)", i, val, err, want)
			}
		}
	}
}

func TestFourWayCrossKernelDifferentialAndInterop(t *testing.T) {
	optsBase := engine.Options{
		PageSize:       512,
		MaxLeafKeys:    3,
		MaxBranchKeys:  3,
		MaxFreelistIDs: 3,
	}

	goSt := engine.NewMemStorage()
	dafnySt := engine.NewMemStorage()
	leanSt := engine.NewMemStorage()
	gobraSt := engine.NewMemStorage()

	goOpts := optsBase
	goOpts.Core = engine.GoCore()
	dafnyOpts := optsBase
	dafnyOpts.Core = verified.NewCore()
	leanOpts := optsBase
	leanOpts.Core = leanverified.NewCore()
	gobraOpts := optsBase
	gobraOpts.Core = gobraverified.NewCore()

	goDB, err := engine.OpenStorage(goSt, &goOpts)
	if err != nil {
		t.Fatalf("open GoCore: %v", err)
	}
	defer goDB.Close()
	dafnyDB, err := verified.OpenStorage(dafnySt, &dafnyOpts)
	if err != nil {
		t.Fatalf("open VerifiedDafnyCore: %v", err)
	}
	defer dafnyDB.Close()
	leanDB, err := leanverified.OpenStorage(leanSt, &leanOpts)
	if err != nil {
		t.Fatalf("open LeanVerifiedCore: %v", err)
	}
	defer leanDB.Close()
	gobraDB, err := gobraverified.OpenStorage(gobraSt, &gobraOpts)
	if err != nil {
		t.Fatalf("open GobraVerifiedCore: %v", err)
	}
	defer gobraDB.Close()

	rng := rand.New(rand.NewSource(20260404))
	oracle := make(map[string]string)

	for step := 0; step < 200; step++ {
		key := fmt.Sprintf("key-%02d", rng.Intn(40))
		if rng.Intn(3) == 0 {
			delete(oracle, key)
			for name, db := range map[string]*engine.DB{"go": goDB, "dafny": dafnyDB, "lean": leanDB, "gobra": gobraDB} {
				if err := db.Delete([]byte(key)); err != nil {
					t.Fatalf("step %d %s Delete(%q): %v", step, name, key, err)
				}
			}
		} else {
			val := fmt.Sprintf("val-%03d-%d", step, rng.Intn(1000))
			oracle[key] = val
			for name, db := range map[string]*engine.DB{"go": goDB, "dafny": dafnyDB, "lean": leanDB, "gobra": gobraDB} {
				if err := db.Put([]byte(key), []byte(val)); err != nil {
					t.Fatalf("step %d %s Put(%q): %v", step, name, key, err)
				}
			}
		}

		if step%25 == 0 {
			for name, db := range map[string]*engine.DB{"go": goDB, "dafny": dafnyDB, "lean": leanDB, "gobra": gobraDB} {
				if err := db.Validate(); err != nil {
					t.Fatalf("step %d %s Validate: %v", step, name, err)
				}
				got, err := db.ReadTreeAtRoot(db.Meta().Root)
				if err != nil {
					t.Fatalf("step %d %s ReadTreeAtRoot: %v", step, name, err)
				}
				if !reflect.DeepEqual(got, oracle) {
					t.Fatalf("step %d %s state mismatch vs oracle", step, name)
				}
			}
		}
	}

	// Quad-directional on-disk interoperability: every engine opens and validates
	// a durable image written by GobraVerifiedCore, and GobraVerifiedCore opens
	// images written by GoCore, VerifiedDafnyCore, and LeanVerifiedCore.
	for name, st := range map[string]*engine.MemStorage{"go": goSt, "dafny": dafnySt, "lean": leanSt} {
		reopened, err := gobraverified.OpenStorage(st.CloneDurable(), &gobraOpts)
		if err != nil {
			t.Fatalf("GobraVerifiedCore reopen of %s image: %v", name, err)
		}
		if err := reopened.Validate(); err != nil {
			t.Fatalf("GobraVerifiedCore validate of %s image: %v", name, err)
		}
		got, err := reopened.ReadTreeAtRoot(reopened.Meta().Root)
		if err != nil {
			t.Fatalf("GobraVerifiedCore read of %s image: %v", name, err)
		}
		if !reflect.DeepEqual(got, oracle) {
			t.Fatalf("GobraVerifiedCore read mismatch on %s image", name)
		}
		_ = reopened.Close()
	}

	for name, coreImpl := range map[string]engine.Core{
		"go":    engine.GoCore(),
		"dafny": verified.NewCore(),
		"lean":  leanverified.NewCore(),
	} {
		o := optsBase
		o.Core = coreImpl
		reopened, err := engine.OpenStorage(gobraSt.CloneDurable(), &o)
		if err != nil {
			t.Fatalf("%s reopen of GobraVerifiedCore image: %v", name, err)
		}
		if err := reopened.Validate(); err != nil {
			t.Fatalf("%s validate of GobraVerifiedCore image: %v", name, err)
		}
		got, err := reopened.ReadTreeAtRoot(reopened.Meta().Root)
		if err != nil {
			t.Fatalf("%s read of GobraVerifiedCore image: %v", name, err)
		}
		if !reflect.DeepEqual(got, oracle) {
			t.Fatalf("%s read mismatch on GobraVerifiedCore image", name)
		}
		_ = reopened.Close()
	}
}

func TestGobraVerifiedConcurrentReadersAndWriterRace(t *testing.T) {
	st := engine.NewMemStorage()
	db, err := gobraverified.OpenStorage(st, &engine.Options{
		PageSize:       512,
		MaxLeafKeys:    4,
		MaxBranchKeys:  4,
		MaxFreelistIDs: 3,
	})
	if err != nil {
		t.Fatalf("OpenStorage: %v", err)
	}
	defer db.Close()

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
						return tx.Scan(nil, nil, func(_, _ []byte) bool { return true })
					})
				}
			}
		}()
	}

	for i := 0; i < 60; i++ {
		if err := db.Put([]byte(fmt.Sprintf("k%02d", i%15)), []byte(fmt.Sprintf("v%d", i))); err != nil {
			t.Fatalf("Put %d: %v", i, err)
		}
	}
	close(stop)
	wg.Wait()

	if err := db.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}
