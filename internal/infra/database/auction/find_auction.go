package auction

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/avelinoRSN/fullcycle-auction/configuration/logger"
	"github.com/avelinoRSN/fullcycle-auction/internal/entity/auction_entity"
	"github.com/avelinoRSN/fullcycle-auction/internal/internal_error"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func (r* AuctionRepository) FindAuctionById(ctx context.Context, auctionId string) (*auction_entity.Auction, *internal_error.InternalError) {
	filter := bson.M{"_id": auctionId}


	var auctionEntityMongo AuctionEntityMongo
	err := r.Collection.FindOne(ctx, filter).Decode(&auctionEntityMongo)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			logger.Error((fmt.Sprintf("Error trying to find auction by id %s", auctionId)), err)
			return nil, internal_error.NewNotFoundError("Error trying to find auction by id")
		}
		logger.Error("Error trying to find auction by id", err)
		return nil, internal_error.NewInternalServerError("Error trying to find auction by id")
	}
	auctionEntity := &auction_entity.Auction{
		Id:          auctionEntityMongo.Id,
		ProductName: auctionEntityMongo.ProductName,
		Category:    auctionEntityMongo.Category,
		Description: auctionEntityMongo.Description,
		Condition:   auctionEntityMongo.Condition,
		Status:      auctionEntityMongo.Status,
		Timestamp:   time.Unix(auctionEntityMongo.Timestamp, 0),
	}
	return auctionEntity, nil
}


func (r* AuctionRepository) FindAuctions(
	ctx context.Context, 
	status auction_entity.AuctionStatus,
	category, productName string) ([]*auction_entity.Auction, *internal_error.InternalError) {
	filter := bson.M{}

	// Se status for -1, não filtrar por status (retornar todos)
	if status != -1 {
		filter["status"] = status
	}

	if category != "" {
		filter["category"] = category
	}

	if productName != "" {
		filter["product_name"] = primitive.Regex{
			Pattern: productName,
			Options: "i",
		}
	}

	cursor, err := r.Collection.Find(ctx, filter)
	if err != nil {
		logger.Error("Error trying to find auction by id", err)
			return nil, internal_error.NewNotFoundError("Error trying to find auction by id")
	}
	defer cursor.Close(ctx)

	var auctionEntityMongos []AuctionEntityMongo
	if err := cursor.All(ctx, &auctionEntityMongos); err != nil {
		logger.Error("Error trying to find auction by id", err)
		return nil, internal_error.NewInternalServerError("Error trying to find auction by id")
	}

	var auctionEntity []*auction_entity.Auction
	for _, auctionMongo := range auctionEntityMongos {
		auctionEntity = append(auctionEntity, &auction_entity.Auction{
			Id:          auctionMongo.Id,
			ProductName: auctionMongo.ProductName,
			Category:    auctionMongo.Category,
			Description: auctionMongo.Description,
			Condition:   auctionMongo.Condition,
			Status:      auctionMongo.Status,
			Timestamp:   time.Unix(auctionMongo.Timestamp, 0),
		})
	}
	return auctionEntity, nil
}

