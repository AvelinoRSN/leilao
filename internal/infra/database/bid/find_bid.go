package bid

import (
	"context"
	"fmt"
	"time"

	"github.com/avelinoRSN/fullcycle-auction/configuration/logger"
	"github.com/avelinoRSN/fullcycle-auction/internal/entity/bid_entity"
	"github.com/avelinoRSN/fullcycle-auction/internal/internal_error"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (bd *BidRepository) FindBidByAuctionId(
	ctx context.Context,
	auctionId string) ([]bid_entity.Bid, *internal_error.InternalError) {
	filter := bson.M{"auction_id": auctionId}
	cursor, err := bd.Collection.Find(ctx, filter)
	if err != nil {
		logger.Error(fmt.Sprintf("Error trying to find bids by auctionId %s", auctionId), err)
		return nil, internal_error.NewInternalServerError("Error trying to find bids by auction id")
	}
	defer cursor.Close(ctx)

	var bidEntitiesMongos []BidEntityMongo
	if err := cursor.All(ctx, &bidEntitiesMongos); err != nil {
		logger.Error(fmt.Sprintf("Error trying to find bids by auctionId %s", auctionId), err)
		return nil, internal_error.NewInternalServerError("Error trying to find bids by auction id")
	}

	var bidEntities []bid_entity.Bid
	for _, bidEntityMongo := range bidEntitiesMongos {
		bidEntities = append(bidEntities, bid_entity.Bid{
			Id: bidEntityMongo.Id,
			UserId: bidEntityMongo.UserId,
			AuctionId: bidEntityMongo.AuctionId,
			Amount: bidEntityMongo.Amount,
			Timestamp: time.Unix(bidEntityMongo.Timestamp, 0),
		})
	}
	return bidEntities, nil
}

func (bd *BidRepository) FindWinningBidByAuctionId(
	ctx context.Context,
	auctionId string) (*bid_entity.Bid, *internal_error.InternalError) {
	filter := bson.M{"auction_id": auctionId}

	var bidEntityMongo BidEntityMongo
	opts := options.FindOne().SetSort(bson.D{{Key: "amount", Value: -1}})
	err := bd.Collection.FindOne(ctx, filter, opts).Decode(&bidEntityMongo)
	if err != nil {
		logger.Error(fmt.Sprintf("Error trying to find winning bid by auctionId %s", auctionId), err)
		return nil, internal_error.NewInternalServerError("Error trying to find winning bid by auction id")
	}

	bidEntity := &bid_entity.Bid{
		Id: bidEntityMongo.Id,
		UserId: bidEntityMongo.UserId,
		AuctionId: bidEntityMongo.AuctionId,
		Amount: bidEntityMongo.Amount,
		Timestamp: time.Unix(bidEntityMongo.Timestamp, 0),
	}
	return bidEntity, nil
}