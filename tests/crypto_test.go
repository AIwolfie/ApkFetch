package tests

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AIwolfie/ApkFetch/pkg/auth"
)

func TestKeystoreEncryptionRoundtrip(t *testing.T) {
	tempDir := t.TempDir()
	storeFile := filepath.Join(tempDir, "test_session.enc")

	origStore, err := auth.NewCredentialStore()
	if err != nil {
		t.Fatalf("failed to init store: %v", err)
	}

	testSession := &auth.Session{
		Account:     "testuser@gmail.com",
		AuthToken:   "ya29.test_access_token_12345",
		MasterToken: "aas_et/test_master_token",
		GSFID:       0x384729104857291a,
		DeviceModel: "Pixel 7 Pro",
		AuthMethod:  "browser_oauth",
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(1 * time.Hour),
	}

	if err := origStore.SaveSession(testSession); err != nil {
		t.Fatalf("failed to save session: %v", err)
	}

	loaded, err := origStore.LoadSession()
	if err != nil {
		t.Fatalf("failed to load saved session: %v", err)
	}

	if loaded.Account != testSession.Account {
		t.Fatalf("expected account %q, got %q", testSession.Account, loaded.Account)
	}
	if loaded.AuthToken != testSession.AuthToken {
		t.Fatalf("expected token %q, got %q", testSession.AuthToken, loaded.AuthToken)
	}
	if loaded.GSFID != testSession.GSFID {
		t.Fatalf("expected GSFID %016x, got %016x", testSession.GSFID, loaded.GSFID)
	}

	// Test deletion
	if err := origStore.DeleteSession(); err != nil {
		t.Fatalf("failed to delete session: %v", err)
	}

	if origStore.HasSession() {
		t.Fatal("expected store to not have session after delete")
	}

	_ = os.Remove(storeFile)
}

