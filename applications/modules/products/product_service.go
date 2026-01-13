package products

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Service struct {
	repo  *Repository
	cache map[string]bool
}

func NewService(r *Repository) *Service {
	return &Service{repo: r, cache: map[string]bool{}}
}

func (s *Service) CountProducts(ctx context.Context, keyword string) (int64, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$search", Value: bson.M{
			"index": "product_search",
			"text": bson.M{
				"query": keyword,
				"path":  []string{"name", "description", "category", "brand"},
				"fuzzy": bson.M{
					"maxEdits": 2,
				}},
		}}},
		{{Key: "$count", Value: "total"}},
	}

	cursor, err := s.repo.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer cursor.Close(ctx)

	var result []struct {
		Total int64 `bson:"total"`
	}
	if err := cursor.All(ctx, &result); err != nil {
		return 0, err
	}

	if len(result) == 0 {
		return 0, nil
	}

	return result[0].Total, nil
}

func (s *Service) FindWithKeyword(ctx context.Context, keyword string, page int, limit int) ([]Models, error) {

	if page < 1 {
		page = 1
	}
	skip := (page - 1) * limit

	pipeline := mongo.Pipeline{
		{{Key: "$search", Value: bson.M{
			"index": "product_search",
			"text": bson.M{
				"query": keyword,
				"path":  []string{"name", "description", "category", "brand"},
				"fuzzy": bson.M{
					"maxEdits": 2,
				}},
		}}},

		{{Key: "$addFields", Value: bson.M{"score": bson.M{"$meta": "searchScore"}}}},
		{{Key: "$sort", Value: bson.M{"score": -1}}},

		{{Key: "$skip", Value: skip}},
		{{Key: "$limit", Value: limit}},
	}

	cursor, err := s.repo.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var res []Models
	if err := cursor.All(ctx, &res); err != nil {
		return nil, err
	}

	return res, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*Models, error) {

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var res Models
	err = s.repo.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&res)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &res, err
}

func (s *Service) Create(ctx context.Context, user *Models) error {

	_, err := s.repo.collection.InsertOne(ctx, user)
	return err
}

func (s *Service) UpdateStatus(ctx context.Context, id string, status string) error {

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = s.repo.collection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": bson.M{"status": status}},
	)
	return err
}

func (s *Service) Delete(ctx context.Context, id string) error {

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = s.repo.collection.DeleteOne(ctx, bson.M{"_id": objID})
	return err
}
