package db

import "testing"

func TestMemoryDBCharacterSoftDeleteAndRestore(t *testing.T) {
	database := NewMemoryDB()
	if err := database.CreateAccount("tester", "pw", "tester"); err != nil {
		t.Fatalf("create account: %v", err)
	}
	acc, err := database.GetAccount("tester")
	if err != nil || acc == nil {
		t.Fatalf("get account: %v", err)
	}

	char := &Character{
		AccountID: acc.AccountID,
		Name:      "DeletedHero",
		Level:     7,
		MapName:   "0",
		X:         10,
		Y:         20,
		HP:        100,
		MP:        50,
	}
	if err = database.CreateCharacter(char); err != nil {
		t.Fatalf("create character: %v", err)
	}

	active, err := database.GetCharactersByAccount(acc.AccountID)
	if err != nil || len(active) != 1 {
		t.Fatalf("expected one active character, got %d (err=%v)", len(active), err)
	}

	if err = database.DeleteCharacter(char.CharID); err != nil {
		t.Fatalf("delete character: %v", err)
	}

	active, err = database.GetCharactersByAccount(acc.AccountID)
	if err != nil {
		t.Fatalf("list active characters: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("soft-deleted character should not be active, got %d", len(active))
	}

	deletedDB, ok := interface{}(database).(DeletedCharacterDB)
	if !ok {
		t.Fatal("memory database should implement DeletedCharacterDB")
	}
	deleted, err := deletedDB.GetDeletedCharactersByAccount(acc.AccountID)
	if err != nil {
		t.Fatalf("list deleted characters: %v", err)
	}
	if len(deleted) != 1 || deleted[0].Name != "DeletedHero" {
		t.Fatalf("expected deleted character, got %+v", deleted)
	}

	if err = deletedDB.RestoreCharacter(char.CharID); err != nil {
		t.Fatalf("restore character: %v", err)
	}
	active, err = database.GetCharactersByAccount(acc.AccountID)
	if err != nil || len(active) != 1 {
		t.Fatalf("expected restored character, got %d (err=%v)", len(active), err)
	}
}
