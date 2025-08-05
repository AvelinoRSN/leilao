package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/avelinoRSN/fullcycle-auction/configuration/logger"
	"github.com/avelinoRSN/fullcycle-auction/internal/entity/user_entity"
	"github.com/avelinoRSN/fullcycle-auction/internal/internal_error"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserEntityMongo struct {
	Id   string `bson:"_id"`
	Name string `bson:"name"`
}

type UserRepositiry struct {
	Collection *mongo.Collection
}

func NewUserRepositiry(database *mongo.Database) *UserRepositiry {
	return &UserRepositiry{
		Collection: database.Collection("users"),
	}
}

func (r *UserRepositiry) FindUserById(ctx context.Context, userId string) (*user_entity.User, *internal_error.InternalError) {
	filter := bson.M{"_id": userId}

	var userEntityMongo UserEntityMongo

	err := r.Collection.FindOne(ctx, filter).Decode(&userEntityMongo)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			logger.Error(fmt.Sprintf("User not found with this userId = %s", userId), err)
			return nil, internal_error.NewNotFoundError(fmt.Sprintf("User not found with this userId = %s",userId))
		}
		logger.Error("Error trying to find user by userId", err)
		return nil, internal_error.NewInternalServerError("Error trying to find user by userId")

	}

	userEntity := &user_entity.User{
		Id:   userEntityMongo.Id,
		Name: userEntityMongo.Name,
	}

	return userEntity, nil
	
}
