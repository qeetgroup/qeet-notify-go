package qeetnotify_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"testing"

	qn "github.com/qeetgroup/qeet-notify-go"
)

func sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	secret := "whsec_123"
	payload := []byte(`{"event":"delivered","id":"n1"}`)
	sig := sign(secret, payload)

	if err := qn.VerifyWebhookSignature(payload, sig, secret); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := qn.VerifyWebhookSignature(payload, sig, "wrong-secret"); err == nil {
		t.Error("wrong secret was accepted")
	}
	if err := qn.VerifyWebhookSignature([]byte(`{"event":"opened"}`), sig, secret); err == nil {
		t.Error("tampered payload was accepted")
	}
	if err := qn.VerifyWebhookSignature(payload, "deadbeef", secret); err == nil {
		t.Error("signature without sha256= prefix was accepted")
	}
	if err := qn.VerifyWebhookSignature(payload, sig, ""); err == nil {
		t.Error("empty secret was accepted")
	}
}

func TestConstructEventFromRequest(t *testing.T) {
	secret := "whsec_123"
	payload := []byte(`{"event":"delivered","notification_id":"n1"}`)

	req := httptest.NewRequest("POST", "/hooks/qeet", bytes.NewReader(payload))
	req.Header.Set(qn.WebhookSignatureHeader, sign(secret, payload))
	req.Header.Set(qn.WebhookTimestampHeader, "1720000000")

	ev, err := qn.ConstructEventFromRequest(req, secret)
	if err != nil {
		t.Fatalf("ConstructEventFromRequest: %v", err)
	}
	if ev.Timestamp != "1720000000" {
		t.Errorf("Timestamp = %q, want 1720000000", ev.Timestamp)
	}
	var data map[string]any
	if err := ev.Data(&data); err != nil {
		t.Fatalf("Data: %v", err)
	}
	if data["event"] != "delivered" || data["notification_id"] != "n1" {
		t.Errorf("decoded payload = %v", data)
	}
}
