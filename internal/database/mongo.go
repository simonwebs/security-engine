package database

import (
	"context"
	"time"

	"github.com/fadecsolution/security-engine/internal/config"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoStore struct {
	Client   *mongo.Client
	Database *mongo.Database
}

func ConnectMongo(ctx context.Context, cfg config.Config) (*MongoStore, error) {
	clientOptions := options.Client().
		ApplyURI(cfg.MongoURI).
		SetMaxPoolSize(200).
		SetMinPoolSize(10).
		SetMaxConnIdleTime(5 * time.Minute).
		SetServerSelectionTimeout(10 * time.Second).
		SetConnectTimeout(10 * time.Second)

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	return &MongoStore{
		Client:   client,
		Database: client.Database(cfg.MongoDB),
	}, nil
}

func EnsureMongoIndexes(ctx context.Context, db *mongo.Database) error {
	indexes := map[string][]mongo.IndexModel{
		"users": {
			{
				Keys: bson.D{{Key: "email", Value: 1}},
				Options: options.Index().
					SetUnique(true).
					SetName("email_unique"),
			},
			{
				Keys: bson.D{{Key: "googleId", Value: 1}},
				Options: options.Index().
					SetSparse(true).
					SetName("googleId_sparse"),
			},
			{
				Keys: bson.D{{Key: "status", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("status_createdAt"),
			},
		},

		"organizations": {
			{
				Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "name", Value: 1}},
				Options: options.Index().
					SetName("owner_name"),
			},
		},

		"projects": {
			{
				Keys: bson.D{{Key: "organizationId", Value: 1}, {Key: "name", Value: 1}},
				Options: options.Index().
					SetName("organization_project_name"),
			},
			{
				Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("owner_createdAt"),
			},
		},

		"targets": {
			{
				Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "domain", Value: 1}},
				Options: options.Index().
					SetUnique(true).
					SetName("owner_domain_unique"),
			},
			{
				Keys: bson.D{{Key: "verified", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("verified_createdAt"),
			},
		},

		"scan_runs": {
			{
				Keys: bson.D{{Key: "targetId", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("target_createdAt"),
			},
			{
				Keys: bson.D{{Key: "status", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("status_createdAt"),
			},
			{
				Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("owner_scan_createdAt"),
			},
		},

		"findings": {
			{
				Keys: bson.D{{Key: "scanId", Value: 1}, {Key: "severity", Value: 1}},
				Options: options.Index().
					SetName("scan_severity"),
			},
			{
				Keys: bson.D{{Key: "targetId", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("target_findings_createdAt"),
			},
			{
				Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "severity", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("owner_severity_createdAt"),
			},
		},

		"audit_logs": {
			{
				Keys: bson.D{{Key: "ownerId", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("owner_audit_createdAt"),
			},
			{
				Keys: bson.D{{Key: "action", Value: 1}, {Key: "createdAt", Value: -1}},
				Options: options.Index().
					SetName("action_createdAt"),
			},
		},
	}

	for collection, collectionIndexes := range indexes {
		if len(collectionIndexes) == 0 {
			continue
		}

		if _, err := db.Collection(collection).Indexes().CreateMany(ctx, collectionIndexes); err != nil {
			return err
		}
	}

	return nil
}
