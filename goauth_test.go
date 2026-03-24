package goauth

import (
	"database/sql"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestNewPanicsOnTypedNilDatabase(t *testing.T) {
	var sqlDB *sql.DB
	assertPanicContains(t, "Config.Database must not be nil", func() {
		_ = New(Config{Database: sqlDB})
	})
}

func TestDetectAdapterPanicsWhenMongoDatabaseMissing(t *testing.T) {
	cfg := Config{Database: &mongo.Client{}}
	assertPanicContains(t, "Config.MongoDatabase must not be empty", func() {
		_ = detectAdapter(cfg)
	})
}

func TestDetectAdapterUsesMongoDatabase(t *testing.T) {
	cfg := Config{Database: &mongo.Client{}, MongoDatabase: "goauth_test"}
	if detectAdapter(cfg) == nil {
		t.Fatal("expected non-nil adapter")
	}
}

func assertPanicContains(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q", want)
		}
		got, ok := r.(string)
		if !ok {
			t.Fatalf("expected panic string, got %T", r)
		}
		if !strings.Contains(got, want) {
			t.Fatalf("panic = %q; want substring %q", got, want)
		}
	}()
	fn()
}
