package database_test

import (
	"testing"
	"time"

	"github.com/ephmrl-team/bloom-root/database"
	"github.com/ephmrl-team/bloom-root/domain"
)

func TestSaveUserUpdatesPublicKeys(t *testing.T) {
	db, err := database.NewDatabase(make([]byte, 32), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	user := &domain.User{
		ID:             "user_1",
		Username:       "user_1",
		MlKemPublicKey: "ml-kem-1",
		EcdhPublicKey:  "x448-1",
		EdPublicKey:    "ed448-1",
		Date:           time.Now().UTC(),
	}
	if err := db.SaveUser(user); err != nil {
		t.Fatal(err)
	}

	user.MlKemPublicKey = "ml-kem-2"
	user.EcdhPublicKey = "x448-2"
	user.EdPublicKey = "ed448-2"
	if err := db.SaveUser(user); err != nil {
		t.Fatal(err)
	}

	saved, err := db.GetUser(user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved == nil {
		t.Fatal("user not found")
	}
	if saved.MlKemPublicKey != user.MlKemPublicKey {
		t.Fatalf("ml-kem key = %q, want %q", saved.MlKemPublicKey, user.MlKemPublicKey)
	}
	if saved.EcdhPublicKey != user.EcdhPublicKey {
		t.Fatalf("x448 key = %q, want %q", saved.EcdhPublicKey, user.EcdhPublicKey)
	}
	if saved.EdPublicKey != user.EdPublicKey {
		t.Fatalf("ed448 key = %q, want %q", saved.EdPublicKey, user.EdPublicKey)
	}
}

func TestSaveUsersUpdatesPublicKeys(t *testing.T) {
	db, err := database.NewDatabase(make([]byte, 32), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	users := []domain.User{{
		ID:             "user_1",
		Username:       "user_1",
		MlKemPublicKey: "ml-kem-1",
		EcdhPublicKey:  "x448-1",
		EdPublicKey:    "ed448-1",
		Date:           time.Now().UTC(),
	}}
	if err := db.SaveUsers(users); err != nil {
		t.Fatal(err)
	}

	users[0].MlKemPublicKey = "ml-kem-2"
	users[0].EcdhPublicKey = "x448-2"
	users[0].EdPublicKey = "ed448-2"
	if err := db.SaveUsers(users); err != nil {
		t.Fatal(err)
	}

	saved, err := db.GetUser(users[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved == nil {
		t.Fatal("user not found")
	}
	if saved.MlKemPublicKey != users[0].MlKemPublicKey {
		t.Fatalf("ml-kem key = %q, want %q", saved.MlKemPublicKey, users[0].MlKemPublicKey)
	}
	if saved.EcdhPublicKey != users[0].EcdhPublicKey {
		t.Fatalf("x448 key = %q, want %q", saved.EcdhPublicKey, users[0].EcdhPublicKey)
	}
	if saved.EdPublicKey != users[0].EdPublicKey {
		t.Fatalf("ed448 key = %q, want %q", saved.EdPublicKey, users[0].EdPublicKey)
	}
}
