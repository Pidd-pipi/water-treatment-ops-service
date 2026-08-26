package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpsStoreGetMissingChain(t *testing.T) {
	s := newOpsStore(nil)
	_, err := s.Get(context.Background(), "missing-id")
	if !errors.Is(err, ErrOpsNotFound) {
		t.Fatalf("expected ErrOpsNotFound chain, got %v", err)
	}
	if code := opsCode(err); code != "not_found" {
		t.Fatalf("expected not_found, got %s", code)
	}
}

func TestOpsStoreUpdateMissingChain(t *testing.T) {
	s := newOpsStore(nil)
	_, err := s.Update(context.Background(), OpsRecord{ID: "missing-id"}, 0)
	if !errors.Is(err, ErrOpsNotFound) {
		t.Fatalf("expected ErrOpsNotFound chain, got %v", err)
	}
	if code := opsCode(err); code != "not_found" {
		t.Fatalf("expected not_found, got %s", code)
	}
}

func TestOpsStoreDeleteMissingChain(t *testing.T) {
	s := newOpsStore(nil)
	err := s.Delete(context.Background(), "missing-id")
	if !errors.Is(err, ErrOpsNotFound) {
		t.Fatalf("expected ErrOpsNotFound chain, got %v", err)
	}
	if code := opsCode(err); code != "not_found" {
		t.Fatalf("expected not_found, got %s", code)
	}
}

func TestOpsStorePutConflictChain(t *testing.T) {
	s := newOpsStore([]OpsRecord{{ID: "dup-id", Status: OpsStatusActive}})
	err := s.Put(context.Background(), OpsRecord{ID: "dup-id"})
	if !errors.Is(err, ErrOpsConflict) {
		t.Fatalf("expected ErrOpsConflict chain, got %v", err)
	}
	if code := opsCode(err); code != "conflict" {
		t.Fatalf("expected conflict, got %s", code)
	}
}

func TestOpsTransitionErrorCodeHTTP(t *testing.T) {
	app := newOpsApp(seedOpsRecords())
	ts := httptest.NewServer(newOpsMux(newUnitStore(), app))
	defer ts.Close()

	// 不存在的记录 -> 404
	resp, err := http.Post(ts.URL+"/api/ops/records/missing-xyz/transition", "application/json", strings.NewReader(`{"target":"active","expected":0,"actor":"t"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing record transition: got %d, want 404", resp.StatusCode)
	}

	// 非法流转 active->queued -> 409
	resp2, err := http.Post(ts.URL+"/api/ops/records/op-001/transition", "application/json", strings.NewReader(`{"target":"queued","expected":1,"actor":"t"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusConflict {
		t.Fatalf("illegal transition: got %d, want 409", resp2.StatusCode)
	}
}

func TestOpsCodeWrappedSentinel(t *testing.T) {
	err := wrapOps("create", "store.put", ErrOpsNotFound)
	if code := opsCode(err); code != "not_found" {
		t.Fatalf("wrapped OpsError should classify by sentinel cause, got %s", code)
	}
}
