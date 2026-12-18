package notifications

import (
	"encoding/json"
	"testing"
)

// TestUserInfo_WireOmitsNameAndEmail pins the managed-mode receipt: the kiosk
// clears the worker's name and email before it publishes, and they must then
// be absent from the event, not present and empty (ADR 0010 rule 7).
func TestUserInfo_WireOmitsNameAndEmail(t *testing.T) {
	b, err := json.Marshal(ReceiptContext{User: UserInfo{ID: "u1", Code: "EMP-1"}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		User map[string]any
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.User["Name"]; ok {
		t.Errorf("Name on the wire: %s", b)
	}
	if _, ok := got.User["Email"]; ok {
		t.Errorf("Email on the wire: %s", b)
	}
	if got.User["Code"] != "EMP-1" {
		t.Errorf("Code: got %v in %s", got.User["Code"], b)
	}
}
