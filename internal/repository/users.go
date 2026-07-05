package repository

import (
	"context"
	"strings"
	"time"

	"github.com/fadecsolution/security-engine/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserRepository struct {
	DB *mongo.Database
}

func NewUserRepository(db *mongo.Database) UserRepository {
	return UserRepository{DB: db}
}

func (r UserRepository) Create(ctx context.Context, user models.User) (models.User, error) {
	now := time.Now().UTC()

	user.ID = bson.NewObjectID()
	user.Email = normalizeEmail(user.Email)
	user.Role = defaultString(user.Role, "user")
	user.Status = defaultString(user.Status, "active")
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.DB.Collection("users").InsertOne(ctx, user)
	return user, err
}

func (r UserRepository) FindByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User

	err := r.DB.Collection("users").FindOne(ctx, bson.M{
		"email": normalizeEmail(email),
	}).Decode(&user)

	return user, err
}

func (r UserRepository) FindByID(ctx context.Context, id bson.ObjectID) (models.User, error) {
	var user models.User

	err := r.DB.Collection("users").FindOne(ctx, bson.M{
		"_id": id,
	}).Decode(&user)

	return user, err
}

func (r UserRepository) UpsertGoogleUser(ctx context.Context, email, name, googleID string) (models.User, error) {
	now := time.Now().UTC()

	update := bson.M{
		"$set": bson.M{
			"email":       normalizeEmail(email),
			"name":        strings.TrimSpace(name),
			"googleId":    strings.TrimSpace(googleID),
			"provider":    "google",
			"status":      "active",
			"updatedAt":   now,
			"lastLoginAt": now,
		},
		"$setOnInsert": bson.M{
			"_id":       bson.NewObjectID(),
			"role":      "user",
			"createdAt": now,
		},
	}

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var user models.User

	err := r.DB.Collection("users").FindOneAndUpdate(
		ctx,
		bson.M{"email": normalizeEmail(email)},
		update,
		opts,
	).Decode(&user)

	return user, err
}

func (r UserRepository) TouchLogin(ctx context.Context, id bson.ObjectID) error {
	now := time.Now().UTC()

	_, err := r.DB.Collection("users").UpdateByID(ctx, id, bson.M{
		"$set": bson.M{
			"lastLoginAt": now,
			"updatedAt":   now,
		},
	})

	return err
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func defaultString(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}

	return value
}
