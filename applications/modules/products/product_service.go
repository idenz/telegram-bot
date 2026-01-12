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

func (s *Service) GetAll(ctx context.Context) ([]Models, error) {

	cursor, err := s.repo.collection.Find(ctx, bson.M{})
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
