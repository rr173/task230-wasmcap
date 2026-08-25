package store

import (
	"context"
	"errors"
	"strings"
	"task230-wasmcap/internal/model"
	"testing"
)

// TestCreateModuleDuplicateSurfacesErrDuplicate verifies that a second insert
// of an identical module (same digest) returns the uniform ErrDuplicate result
// rather than leaking the raw SQLite UNIQUE-constraint error. This is the
// concurrent-submission path: only one request wins the insert; the rest must
// see a consistent "duplicate resource" outcome.
func TestCreateModuleDuplicateSurfacesErrDuplicate(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	const name, digest, source = "demo", "abc123", "src"
	first, err := st.CreateModule(ctx, name, digest, source)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	second, err := st.CreateModule(ctx, name, digest, source)
	if !errors.Is(err, model.ErrDuplicate) {
		t.Fatalf("want %v, got %v", model.ErrDuplicate, err)
	}
	if second == nil {
		t.Fatal("duplicate result module must be populated")
	}
	if second.ID != first.ID {
		t.Fatalf("duplicate module id %q != winner %q", second.ID, first.ID)
	}
	if second.Digest != digest {
		t.Fatalf("duplicate digest %q != %q", second.Digest, digest)
	}

	// The raw driver error must not reach callers; guard against regressions
	// where the constraint string is returned verbatim.
	if msg := err.Error(); strings.Contains(strings.ToLower(msg), "constraint failed") {
		t.Fatalf("raw db error leaked: %s", msg)
	}
}

// TestCreateModuleUniqueConstraintDetection exercises the detector against a
// genuine SQLite UNIQUE violation (bypassing CreateModule's own translation) to
// lock in the code/string match used to intercept the race.
func TestCreateModuleUniqueConstraintDetection(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	if _, err := st.CreateModule(ctx, "a", "d1", "s"); err != nil {
		t.Fatal(err)
	}
	// Hit the UNIQUE(digest) constraint directly so the raw driver error is the
	// input to the detector (not CreateModule's translated ErrDuplicate).
	_, err = st.db.ExecContext(ctx, `INSERT INTO modules(id,name,digest,source,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`,
		"mod-2", "b", "d1", "s", model.ModuleReceived, now(), now())
	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !isUniqueConstraintError(err) {
		t.Fatalf("detector missed real constraint error: %v", err)
	}
}
