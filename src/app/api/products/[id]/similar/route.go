package route

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"hero-kidz/internal/db"
	"hero-kidz/internal/recommend"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	resultLimit  = 4
	queryTimeout = 10 * time.Second
)

// GET handles /api/products/{id}/similar.
func GET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := bson.ObjectIDFromHex(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid product id"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), queryTimeout)
	defer cancel()

	docs, err := loadProducts(ctx)
	if err != nil {
		log.Printf("similar products %s: %v", id, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load recommendations"})
		return
	}

	products := make([]recommend.Product, len(docs))
	for i, d := range docs {
		products[i] = toProduct(d)
	}
	matches, found := recommend.Rank(products, id, resultLimit)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Product not found"})
		return
	}

	result := make([]bson.M, len(matches))
	for i, m := range matches {
		doc := docs[m.Index]
		doc["final_score"] = m.Score
		result[i] = doc
	}
	writeJSON(w, http.StatusOK, result)
}

func loadProducts(ctx context.Context) ([]bson.M, error) {
	collection, err := db.Collection("products")
	if err != nil {
		return nil, err
	}
	projection := bson.M{
		"title": 1, "category": 1, "ageRange": 1, "recommendationText": 1, "description": 1,
		"image": 1, "price": 1, "discount": 1, "ratings": 1, "reviews": 1, "sold": 1,
	}
	cursor, err := collection.Find(ctx, bson.M{}, options.Find().SetProjection(projection))
	if err != nil {
		return nil, err
	}
	var docs []bson.M
	err = cursor.All(ctx, &docs)
	return docs, err
}

func toProduct(d bson.M) recommend.Product {
	str := func(key string) string {
		s, _ := d[key].(string)
		return s
	}
	text := str("recommendationText")
	if text == "" {
		text = str("title") + " " + str("description")
	}
	id, _ := d["_id"].(bson.ObjectID)
	return recommend.Product{ID: id.Hex(), Text: text, Category: str("category"), AgeRange: str("ageRange")}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	payload, err := json.Marshal(body)
	if err != nil {
		log.Printf("encode response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}
