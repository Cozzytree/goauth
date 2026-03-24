// Package mongo provides a goauth db.Adapter backed by MongoDB.
//
// Usage:
//
//	client, _ := mongo.Connect(ctx, options.Client().ApplyURI(uri))
//	adapter := mongoauth.New(client, "myapp")
//	adapter.EnsureIndexes(ctx)  // create indexes once at startup
//
//	auth := goauth.New(goauth.Config{Database: client, ...})
package mongo

import (
	"context"
	"time"

	goauthdb "github.com/Cozzytree/goauth/db"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Compile-time check.
var _ goauthdb.Adapter = (*MongoAdapter)(nil)

// MongoAdapter implements db.Adapter on top of a MongoDB database.
type MongoAdapter struct {
	users         *mongo.Collection
	accounts      *mongo.Collection
	sessions      *mongo.Collection
	verifications *mongo.Collection
}

// New returns a MongoAdapter using the given client and database name.
func New(client *mongo.Client, dbName string) *MongoAdapter {
	mdb := client.Database(dbName)
	return &MongoAdapter{
		users:         mdb.Collection("goauth_users"),
		accounts:      mdb.Collection("goauth_accounts"),
		sessions:      mdb.Collection("goauth_sessions"),
		verifications: mdb.Collection("goauth_verifications"),
	}
}

// EnsureIndexes creates the unique indexes required by goauth.
// Call once at application startup.
func (a *MongoAdapter) EnsureIndexes(ctx context.Context) error {
	indexes := []struct {
		coll    *mongo.Collection
		model   mongo.IndexModel
	}{
		{a.users, mongo.IndexModel{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		}},
		{a.accounts, mongo.IndexModel{
			Keys:    bson.D{{Key: "provider", Value: 1}, {Key: "provider_account_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		}},
		{a.sessions, mongo.IndexModel{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true),
		}},
		{a.sessions, mongo.IndexModel{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		}},
		{a.verifications, mongo.IndexModel{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true),
		}},
		{a.verifications, mongo.IndexModel{
			Keys: bson.D{{Key: "identifier", Value: 1}},
		}},
	}

	for _, idx := range indexes {
		if _, err := idx.coll.Indexes().CreateOne(ctx, idx.model); err != nil {
			return err
		}
	}
	return nil
}

func now() time.Time { return time.Now().UTC() }

// ── User ──────────────────────────────────────────────────────────────────────

type userDoc struct {
	ID            string    `bson:"_id"`
	Email         string    `bson:"email"`
	EmailVerified bool      `bson:"email_verified"`
	Name          string    `bson:"name"`
	Image         string    `bson:"image"`
	CreatedAt     time.Time `bson:"created_at"`
	UpdatedAt     time.Time `bson:"updated_at"`
}

func toUserDoc(u *goauthdb.User) userDoc {
	return userDoc{ID: u.ID, Email: u.Email, EmailVerified: u.EmailVerified, Name: u.Name, Image: u.Image, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}

func fromUserDoc(d userDoc) *goauthdb.User {
	return &goauthdb.User{ID: d.ID, Email: d.Email, EmailVerified: d.EmailVerified, Name: d.Name, Image: d.Image, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

func (a *MongoAdapter) CreateUser(ctx context.Context, u *goauthdb.User) (*goauthdb.User, error) {
	u.CreatedAt = now()
	u.UpdatedAt = u.CreatedAt
	if _, err := a.users.InsertOne(ctx, toUserDoc(u)); err != nil {
		return nil, err
	}
	return u, nil
}

func (a *MongoAdapter) GetUserByID(ctx context.Context, id string) (*goauthdb.User, error) {
	var d userDoc
	if err := a.users.FindOne(ctx, bson.M{"_id": id}).Decode(&d); err != nil {
		return nil, err
	}
	return fromUserDoc(d), nil
}

func (a *MongoAdapter) GetUserByEmail(ctx context.Context, email string) (*goauthdb.User, error) {
	var d userDoc
	if err := a.users.FindOne(ctx, bson.M{"email": email}).Decode(&d); err != nil {
		return nil, err
	}
	return fromUserDoc(d), nil
}

func (a *MongoAdapter) UpdateUser(ctx context.Context, u *goauthdb.User) (*goauthdb.User, error) {
	u.UpdatedAt = now()
	_, err := a.users.UpdateOne(ctx, bson.M{"_id": u.ID}, bson.M{"$set": bson.M{
		"email": u.Email, "email_verified": u.EmailVerified,
		"name": u.Name, "image": u.Image, "updated_at": u.UpdatedAt,
	}})
	return u, err
}

func (a *MongoAdapter) DeleteUser(ctx context.Context, id string) error {
	_, err := a.users.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// ── Account ───────────────────────────────────────────────────────────────────

type accountDoc struct {
	ID                   string     `bson:"_id"`
	UserID               string     `bson:"user_id"`
	Provider             string     `bson:"provider"`
	ProviderAccountID    string     `bson:"provider_account_id"`
	PasswordHash         *string    `bson:"password_hash"`
	AccessToken          string     `bson:"access_token"`
	RefreshToken         string     `bson:"refresh_token"`
	AccessTokenExpiresAt *time.Time `bson:"access_token_expires_at"`
	Scope                string     `bson:"scope"`
	CreatedAt            time.Time  `bson:"created_at"`
	UpdatedAt            time.Time  `bson:"updated_at"`
}

func toAccountDoc(acc *goauthdb.Account) accountDoc {
	return accountDoc{
		ID: acc.ID, UserID: acc.UserID, Provider: acc.Provider,
		ProviderAccountID: acc.ProviderAccountID, PasswordHash: acc.PasswordHash,
		AccessToken: acc.AccessToken, RefreshToken: acc.RefreshToken,
		AccessTokenExpiresAt: acc.AccessTokenExpiresAt, Scope: acc.Scope,
		CreatedAt: acc.CreatedAt, UpdatedAt: acc.UpdatedAt,
	}
}

func fromAccountDoc(d accountDoc) *goauthdb.Account {
	return &goauthdb.Account{
		ID: d.ID, UserID: d.UserID, Provider: d.Provider,
		ProviderAccountID: d.ProviderAccountID, PasswordHash: d.PasswordHash,
		AccessToken: d.AccessToken, RefreshToken: d.RefreshToken,
		AccessTokenExpiresAt: d.AccessTokenExpiresAt, Scope: d.Scope,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func (a *MongoAdapter) CreateAccount(ctx context.Context, acc *goauthdb.Account) (*goauthdb.Account, error) {
	acc.CreatedAt = now()
	acc.UpdatedAt = acc.CreatedAt
	if _, err := a.accounts.InsertOne(ctx, toAccountDoc(acc)); err != nil {
		return nil, err
	}
	return acc, nil
}

func (a *MongoAdapter) GetAccountByProvider(ctx context.Context, provider, providerAccountID string) (*goauthdb.Account, error) {
	var d accountDoc
	err := a.accounts.FindOne(ctx, bson.M{
		"provider": provider, "provider_account_id": providerAccountID,
	}).Decode(&d)
	if err != nil {
		return nil, err
	}
	return fromAccountDoc(d), nil
}

func (a *MongoAdapter) GetAccountsByUserID(ctx context.Context, userID string) ([]*goauthdb.Account, error) {
	cursor, err := a.accounts.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var accounts []*goauthdb.Account
	for cursor.Next(ctx) {
		var d accountDoc
		if err := cursor.Decode(&d); err != nil {
			return nil, err
		}
		accounts = append(accounts, fromAccountDoc(d))
	}
	return accounts, cursor.Err()
}

func (a *MongoAdapter) UpdateAccount(ctx context.Context, acc *goauthdb.Account) (*goauthdb.Account, error) {
	acc.UpdatedAt = now()
	_, err := a.accounts.UpdateOne(ctx, bson.M{"_id": acc.ID}, bson.M{"$set": bson.M{
		"password_hash":           acc.PasswordHash,
		"access_token":            acc.AccessToken,
		"refresh_token":           acc.RefreshToken,
		"access_token_expires_at": acc.AccessTokenExpiresAt,
		"scope":                   acc.Scope,
		"updated_at":              acc.UpdatedAt,
	}})
	return acc, err
}

func (a *MongoAdapter) DeleteAccount(ctx context.Context, id string) error {
	_, err := a.accounts.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// ── Session ───────────────────────────────────────────────────────────────────

type sessionDoc struct {
	ID        string    `bson:"_id"`
	UserID    string    `bson:"user_id"`
	Token     string    `bson:"token"`
	ExpiresAt time.Time `bson:"expires_at"`
	IPAddress string    `bson:"ip_address"`
	UserAgent string    `bson:"user_agent"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

func toSessionDoc(s *goauthdb.Session) sessionDoc {
	return sessionDoc{
		ID: s.ID, UserID: s.UserID, Token: s.Token, ExpiresAt: s.ExpiresAt,
		IPAddress: s.IPAddress, UserAgent: s.UserAgent,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}

func fromSessionDoc(d sessionDoc) *goauthdb.Session {
	return &goauthdb.Session{
		ID: d.ID, UserID: d.UserID, Token: d.Token, ExpiresAt: d.ExpiresAt,
		IPAddress: d.IPAddress, UserAgent: d.UserAgent,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func (a *MongoAdapter) CreateSession(ctx context.Context, s *goauthdb.Session) (*goauthdb.Session, error) {
	s.CreatedAt = now()
	s.UpdatedAt = s.CreatedAt
	if _, err := a.sessions.InsertOne(ctx, toSessionDoc(s)); err != nil {
		return nil, err
	}
	return s, nil
}

func (a *MongoAdapter) GetSessionByToken(ctx context.Context, token string) (*goauthdb.Session, error) {
	var d sessionDoc
	if err := a.sessions.FindOne(ctx, bson.M{"token": token}).Decode(&d); err != nil {
		return nil, err
	}
	return fromSessionDoc(d), nil
}

func (a *MongoAdapter) ListSessionsByUserID(ctx context.Context, userID string) ([]*goauthdb.Session, error) {
	cursor, err := a.sessions.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var sessions []*goauthdb.Session
	for cursor.Next(ctx) {
		var d sessionDoc
		if err := cursor.Decode(&d); err != nil {
			return nil, err
		}
		sessions = append(sessions, fromSessionDoc(d))
	}
	return sessions, cursor.Err()
}

func (a *MongoAdapter) DeleteSession(ctx context.Context, token string) error {
	_, err := a.sessions.DeleteOne(ctx, bson.M{"token": token})
	return err
}

func (a *MongoAdapter) DeleteSessionsByUserID(ctx context.Context, userID string) error {
	_, err := a.sessions.DeleteMany(ctx, bson.M{"user_id": userID})
	return err
}

// ── Verification ──────────────────────────────────────────────────────────────

type verificationDoc struct {
	ID         string    `bson:"_id"`
	Identifier string    `bson:"identifier"`
	Token      string    `bson:"token"`
	Value      string    `bson:"value"`
	ExpiresAt  time.Time `bson:"expires_at"`
	CreatedAt  time.Time `bson:"created_at"`
}

func (a *MongoAdapter) CreateVerification(ctx context.Context, v *goauthdb.Verification) (*goauthdb.Verification, error) {
	v.CreatedAt = now()
	_, err := a.verifications.InsertOne(ctx, verificationDoc{
		ID: v.ID, Identifier: v.Identifier, Token: v.Token, Value: v.Value,
		ExpiresAt: v.ExpiresAt, CreatedAt: v.CreatedAt,
	})
	return v, err
}

func (a *MongoAdapter) GetVerificationByToken(ctx context.Context, token string) (*goauthdb.Verification, error) {
	var d verificationDoc
	if err := a.verifications.FindOne(ctx, bson.M{"token": token}).Decode(&d); err != nil {
		return nil, err
	}
	return &goauthdb.Verification{
		ID: d.ID, Identifier: d.Identifier, Token: d.Token, Value: d.Value,
		ExpiresAt: d.ExpiresAt, CreatedAt: d.CreatedAt,
	}, nil
}

func (a *MongoAdapter) DeleteVerification(ctx context.Context, id string) error {
	_, err := a.verifications.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (a *MongoAdapter) DeleteVerificationsByIdentifier(ctx context.Context, identifier string) error {
	_, err := a.verifications.DeleteMany(ctx, bson.M{"identifier": identifier})
	return err
}
