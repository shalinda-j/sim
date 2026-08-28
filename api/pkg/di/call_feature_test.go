package di

import (
	"context"
	"errors"
	"testing"
)

func TestVoiceCallsAreDisabledInProduction(t *testing.T) {
	if voiceCallsEnabled || voiceCallListenersEnabled || voiceCallSchemaEnabled {
		t.Fatal("all voice-call runtime surfaces must remain disabled")
	}
}

func TestReadinessCheckFailsWhenPostgresFails(t *testing.T) {
	want := errors.New("postgres unavailable")
	err := readinessCheck(context.Background(), func(context.Context) error { return want }, func(context.Context) error { return nil })
	if !errors.Is(err, want) {
		t.Fatalf("expected postgres error, got %v", err)
	}
}

func TestReadinessCheckFailsWhenRedisFails(t *testing.T) {
	want := errors.New("redis unavailable")
	err := readinessCheck(context.Background(), func(context.Context) error { return nil }, func(context.Context) error { return want })
	if !errors.Is(err, want) {
		t.Fatalf("expected redis error, got %v", err)
	}
}

func TestReadinessCheckPassesWhenDependenciesPass(t *testing.T) {
	if err := readinessCheck(context.Background(), func(context.Context) error { return nil }, func(context.Context) error { return nil }); err != nil {
		t.Fatalf("expected ready, got %v", err)
	}
}
