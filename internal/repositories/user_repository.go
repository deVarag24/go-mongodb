package repositories

import (
	"context"
	"time"

	"github.com/deVarag24/go-mongodb/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository interface {
	GetUserById(id string) (model.User, error)
	CreateUser(user model.User) (model.User, error)
	DeleteUser(id string) error
}

type userRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) UserRepository {
	collection := db.Collection("users")
	return &userRepository{
		collection: collection,
	}
}

func (r *userRepository) GetUserById(id string) (model.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user model.User
	userId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return user, err
	}

	err = r.collection.FindOne(ctx, bson.M{"_id": userId}).Decode(&user)
	if err != nil {
		return user, err
	}

	return user, nil
}

func (r *userRepository) CreateUser(user model.User) (model.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		return model.User{}, err
	}

	user.Id = result.InsertedID.(primitive.ObjectID)
	return user, nil
}

func (r *userRepository) DeleteUser(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = r.collection.DeleteOne(ctx, bson.M{"_id": userId})
	return err
}
