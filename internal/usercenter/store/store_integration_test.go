//go:build integration

package store_test

import (
	"context"
	"testing"

	tcmysql "github.com/testcontainers/testcontainers-go/modules/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/ashwinyue/monster/internal/usercenter/model"
	"github.com/ashwinyue/monster/internal/usercenter/store"
)

// TestUserStoreLifecycle runs the real SQL against MySQL 8, including the
// unique-username constraint and the generated schema.
func TestUserStoreLifecycle(t *testing.T) {
	ctx := context.Background()

	container, err := tcmysql.Run(ctx, "mysql:8.0",
		tcmysql.WithDatabase("monster"),
		tcmysql.WithUsername("monster"),
		tcmysql.WithPassword("monster-dev-password"),
		tcmysql.WithScripts("../../../configs/monster.sql"),
	)
	if err != nil {
		t.Fatalf("start mysql: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	dsn, err := container.ConnectionString(ctx, "parseTime=true")
	if err != nil {
		t.Fatalf("dsn: %v", err)
	}
	db, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open gorm: %v", err)
	}
	s := store.NewStore(db)

	user := &model.UserM{
		Username: "alice",
		Password: "hashed",
		Nickname: "Alice",
		Email:    "alice@example.com",
		Phone:    "13800138000",
		Status:   "active",
	}
	if err := s.Users().Create(ctx, user); err != nil {
		t.Fatalf("create: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("create did not populate the id")
	}

	got, err := s.Users().Fetch(ctx, map[string]any{"username": "alice"})
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if got.Email != "alice@example.com" {
		t.Fatalf("email = %q", got.Email)
	}

	got.Nickname = "Alice Updated"
	if err := s.Users().Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err = s.Users().Fetch(ctx, map[string]any{"username": "alice"})
	if err != nil {
		t.Fatalf("re-fetch: %v", err)
	}
	if got.Nickname != "Alice Updated" {
		t.Fatalf("nickname = %q", got.Nickname)
	}

	duplicate := &model.UserM{
		Username: "alice", Password: "x", Nickname: "x", Email: "x@example.com", Phone: "1", Status: "active",
	}
	if err := s.Users().Create(ctx, duplicate); err == nil {
		t.Fatal("duplicate username was accepted")
	}

	if err := s.Users().Delete(ctx, map[string]any{"username": "alice"}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Users().Fetch(ctx, map[string]any{"username": "alice"}); err == nil {
		t.Fatal("user still present after delete")
	}
}
