package auth

import (
	"testing"

	"github.com/xinchao/server-go/internal/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupAuthTest(t *testing.T) (*Service, *gorm.DB) {
	dsn := "host=localhost port=5432 user=xinchao password=xinchao123 dbname=xinchao sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("cannot connect to test database: %v", err)
	}
	db.AutoMigrate(&user.User{})
	repo := user.NewRepository(db)
	svc := NewService(repo, "test-jwt-secret", "", "", "")
	return svc, db
}

func TestLoginOrCreateByEmail(t *testing.T) {
	svc, db := setupAuthTest(t)
	email := "auth_test@example.com"

	// First login creates user
	token, u, err := svc.LoginOrCreateByEmail(email)
	if err != nil {
		t.Fatalf("LoginOrCreateByEmail failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if user.StringValue(u.Email) != email {
		t.Fatalf("expected email %s, got %s", email, user.StringValue(u.Email))
	}

	// Second login returns same user
	token2, u2, err := svc.LoginOrCreateByEmail(email)
	if err != nil {
		t.Fatalf("second LoginOrCreateByEmail failed: %v", err)
	}
	if token2 == "" {
		t.Fatal("expected non-empty token on second login")
	}
	if u2.ID != u.ID {
		t.Fatalf("expected same user ID, got %d vs %d", u.ID, u2.ID)
	}

	// Cleanup
	db.Delete(u)
}
