package bid_usecase

import (
	"context"

	"github.com/avelinoRSN/fullcycle-auction/internal/internal_error"
)

func (bu *BidUseCase) FindBidByAuctionId(ctx context.Context, auctionId string) ([]*BidOutputDTO, *internal_error.InternalError) {

	bidList, err :=  bu.BidRepository.FindBidByAuctionId(ctx, auctionId)
	if err != nil {
		return nil, err
	}

	var bidOutputs []*BidOutputDTO
	for _, bid := range bidList {
		bidOutputs = append(bidOutputs, &BidOutputDTO{
			Id: bid.Id,
			UserId: bid.UserId,
			AuctionId: bid.AuctionId,
			Amount: bid.Amount,	
			Timestamp: bid.Timestamp,
		})
	}

	return bidOutputs, nil
}

func (bu *BidUseCase) FindWinningBidByAuctionId(ctx context.Context, auctionId string) (*BidOutputDTO, *internal_error.InternalError) {
	bidEntity, err :=  bu.BidRepository.FindWinningBidByAuctionId(ctx, auctionId)
	if err != nil {
		return nil, err
	}

	bidOutput := &BidOutputDTO{
		Id: bidEntity.Id,
		UserId: bidEntity.UserId,
		AuctionId: bidEntity.AuctionId,
		Amount: bidEntity.Amount,
		Timestamp: bidEntity.Timestamp,
	}

	return bidOutput, nil
}