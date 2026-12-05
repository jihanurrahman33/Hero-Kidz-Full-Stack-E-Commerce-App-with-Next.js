// Package db provides the shared MongoDB connection for Go route handlers.
package db

import (
	"errors"
	"os"
	"sync"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	mu     sync.Mutex
	client *mongo.Client
)

// Collection returns a collection in the DBNAME database, connecting on first use.
func Collection(name string) (*mongo.Collection, error) {
	uri, dbName := os.Getenv("MONGODB_URI"), os.Getenv("DBNAME")
	if uri == "" || dbName == "" {
		return nil, errors.New("MONGODB_URI and DBNAME must be set")
	}

	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		api := options.ServerAPI(options.ServerAPIVersion1).SetStrict(true).SetDeprecationErrors(true)
		c, err := mongo.Connect(options.Client().ApplyURI(uri).SetServerAPIOptions(api))
		if err != nil {
			return nil, err
		}
		client = c
	}
	return client.Database(dbName).Collection(name), nil
}
