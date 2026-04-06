// base.go implements mongodb package logic for {{SERVICE}} (internal/adapters/outbound/mongodb/base.go).
// This file uses the btaskee shared database library for MongoDB connectivity.
//
// The database.MongoDBClient from go-services-model-v2 handles connection management,
// health checks, and provides access to the underlying mongo driver client.
//
// TODO: Create your repository struct here. Example:
//
//	type MongoDBExampleRepository struct {
//	    client  *database.MongoDBClient
//	    isoCode string
//	    logger  *zap.Logger
//	}
//
//	func NewMongoDBExampleRepository(client *database.MongoDBClient, isoCode string, logger *zap.Logger) *MongoDBExampleRepository {
//	    return &MongoDBExampleRepository{client: client, isoCode: isoCode, logger: logger}
//	}
package mongodb
