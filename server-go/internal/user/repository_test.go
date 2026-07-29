package user

import (
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost port=5432 user=xinchao password=xinchao123 dbname=xinchao sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("cannot connect to test database: %v", err)
	}
	db.AutoMigrate(&User{})
	return db
}

func TestCreateAndGetByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	email := "test_create@example.com"
	u, err := repo.CreateByEmail(email)
	if err != nil {
		t.Fatalf("CreateByEmail failed: %v", err)
	}
	if u.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if StringValue(u.Email) != email {
		t.Fatalf("expected email %s, got %s", email, StringValue(u.Email))
	}

	found, err := repo.GetByEmail(email)
	if err != nil {
		t.Fatalf("GetByEmail failed: %v", err)
	}
	if found.ID != u.ID {
		t.Fatalf("expected ID %d, got %d", u.ID, found.ID)
	}

	// Cleanup
	db.Delete(u)
}

func TestCreateByGoogle(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	googleID := "google-test-123"
	email := "test_google@example.com"
	u, err := repo.CreateByGoogle(googleID, email)
	if err != nil {
		t.Fatalf("CreateByGoogle failed: %v", err)
	}
	if u.GoogleID != googleID {
		t.Fatalf("expected GoogleID %s, got %s", googleID, u.GoogleID)
	}

	found, err := repo.GetByGoogleID(googleID)
	if err != nil {
		t.Fatalf("GetByGoogleID failed: %v", err)
	}
	if found.ID != u.ID {
		t.Fatalf("expected ID %d, got %d", u.ID, found.ID)
	}

	// Cleanup
	db.Delete(u)
}

func TestGetByEmailNotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	_, err := repo.GetByEmail("nonexistent@example.com")
	if err == nil {
		t.Fatal("expected error for nonexistent email")
	}
}
