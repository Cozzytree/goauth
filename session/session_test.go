package session

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Cozzytree/goauth/db"
)

type cacheStoreMock struct {
	deleted map[string]int
}

func (c *cacheStoreMock) Get(string) (string, bool) {
	return "", false
}

func (c *cacheStoreMock) Set(string, string, time.Duration) {}

func (c *cacheStoreMock) Delete(key string) {
	if c.deleted == nil {
		c.deleted = make(map[string]int)
	}
	c.deleted[key]++
}

type sessionDBMock struct {
	sessionsByUser map[string][]*db.Session
	deletedTokens  []string
	deletedUsers   []string
}

func (m *sessionDBMock) CreateUser(context.Context, *db.User) (*db.User, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) GetUserByID(context.Context, string) (*db.User, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) GetUserByEmail(context.Context, string) (*db.User, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) UpdateUser(context.Context, *db.User) (*db.User, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) DeleteUser(context.Context, string) error {
	return errors.New("not implemented")
}

func (m *sessionDBMock) CreateAccount(context.Context, *db.Account) (*db.Account, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) GetAccountByProvider(context.Context, string, string) (*db.Account, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) GetAccountsByUserID(context.Context, string) ([]*db.Account, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) UpdateAccount(context.Context, *db.Account) (*db.Account, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) DeleteAccount(context.Context, string) error {
	return errors.New("not implemented")
}

func (m *sessionDBMock) CreateSession(context.Context, *db.Session) (*db.Session, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) GetSessionByToken(context.Context, string) (*db.Session, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) ListSessionsByUserID(_ context.Context, userID string) ([]*db.Session, error) {
	return m.sessionsByUser[userID], nil
}

func (m *sessionDBMock) DeleteSession(_ context.Context, token string) error {
	m.deletedTokens = append(m.deletedTokens, token)
	return nil
}

func (m *sessionDBMock) DeleteSessionsByUserID(_ context.Context, userID string) error {
	m.deletedUsers = append(m.deletedUsers, userID)
	return nil
}

func (m *sessionDBMock) CreateVerification(context.Context, *db.Verification) (*db.Verification, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) GetVerificationByToken(context.Context, string) (*db.Verification, error) {
	return nil, errors.New("not implemented")
}

func (m *sessionDBMock) DeleteVerification(context.Context, string) error {
	return errors.New("not implemented")
}

func (m *sessionDBMock) DeleteVerificationsByIdentifier(context.Context, string) error {
	return errors.New("not implemented")
}

func TestDeleteEvictsSecondaryStoreToken(t *testing.T) {
	mockDB := &sessionDBMock{}
	cache := &cacheStoreMock{}
	m := NewManager(Config{DB: mockDB, SecondaryStore: cache})

	r := httptest.NewRequest("POST", "/auth/signout", nil)
	r.Header.Set("Authorization", "Bearer tok_delete")
	w := httptest.NewRecorder()

	if err := m.Delete(context.Background(), w, r); err != nil {
		t.Fatalf("Delete error: %v", err)
	}

	if len(mockDB.deletedTokens) != 1 || mockDB.deletedTokens[0] != "tok_delete" {
		t.Fatalf("DeleteSession called with %v; want [tok_delete]", mockDB.deletedTokens)
	}
	if cache.deleted["session:tok_delete"] != 1 {
		t.Fatalf("cache delete count for token = %d; want 1", cache.deleted["session:tok_delete"])
	}
}

func TestDeleteAllForUserEvictsAllSecondaryStoreTokens(t *testing.T) {
	mockDB := &sessionDBMock{
		sessionsByUser: map[string][]*db.Session{
			"u1": {
				{Token: "tok1"},
				{Token: "tok2"},
			},
		},
	}
	cache := &cacheStoreMock{}
	m := NewManager(Config{DB: mockDB, SecondaryStore: cache})

	if err := m.DeleteAllForUser(context.Background(), "u1"); err != nil {
		t.Fatalf("DeleteAllForUser error: %v", err)
	}

	if len(mockDB.deletedUsers) != 1 || mockDB.deletedUsers[0] != "u1" {
		t.Fatalf("DeleteSessionsByUserID called with %v; want [u1]", mockDB.deletedUsers)
	}
	if cache.deleted["session:tok1"] != 1 || cache.deleted["session:tok2"] != 1 {
		t.Fatalf("cache delete counts = %#v; want tok1=1 tok2=1", cache.deleted)
	}
}
