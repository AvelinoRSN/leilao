package auction_usecase

import (
	"context"

	"github.com/avelinoRSN/fullcycle-auction/internal/entity/auction_entity"
	"github.com/avelinoRSN/fullcycle-auction/internal/internal_error"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/bid_usecase"
)

func (auctionUsecase *AuctionUsecase) FindAuctionById(ctx context.Context, auctionId string) (*AuctionOutputDTO, *internal_error.InternalError) {

	auction, err := auctionUsecase.auctionRepositoryInterface.FindAuctionById(ctx, auctionId)

	if err != nil {
		return nil, err
	}

	return &AuctionOutputDTO{
		Id:          auction.Id,
		ProductName: auction.ProductName,
		Category:    auction.Category,
		Description: auction.Description,
		Condition:   ProductCondition(auction.Condition),
		Status:      AuctionStatus(auction.Status),
		Timestamp:   auction.Timestamp,
	}, nil
}

func (auctionUsecase *AuctionUsecase) FindAuctions(
	ctx context.Context, 
	status AuctionStatus,
	category, productName string) ([]*AuctionOutputDTO, *internal_error.InternalError) {
	auctionEntities, err := auctionUsecase.auctionRepositoryInterface.FindAuctions(
		ctx, auction_entity.AuctionStatus(status), category, productName)

	if err != nil {
		return nil, err
	}
	
	var auctionOutputs []*AuctionOutputDTO
	for _, value  := range auctionEntities {
		auctionOutputs = append(auctionOutputs, &AuctionOutputDTO{
			Id:          value.Id,
			ProductName: value.ProductName,
			Category:    value.Category,
			Description: value.Description,
			Condition:   ProductCondition(value.Condition),
			Status:      AuctionStatus(value.Status),
			Timestamp:   value.Timestamp,
		})
	}

	return auctionOutputs, nil
}

func(au *AuctionUsecase) FindWinningBidByAuctionId(
	ctx context.Context,
	auctionId string) (*WinningInfoOutputDTO, *internal_error.InternalError) {
	auction, err := au.auctionRepositoryInterface.FindAuctionById(ctx, auctionId)
	if err != nil {
		return nil, err
	}
	auctionOutputDTO := AuctionOutputDTO{
		Id:          auction.Id,
		ProductName: auction.ProductName,
		Category:    auction.Category,
		Description: auction.Description,
		Condition:   ProductCondition(auction.Condition),
		Status:      AuctionStatus(auction.Status),
		Timestamp:   auction.Timestamp,
	}

	bidWinning, err := au.bidRepositoryInterface.FindWinningBidByAuctionId(ctx, auction.Id)
	if err != nil {
		return &WinningInfoOutputDTO{
			Auction: auctionOutputDTO,
			Bid: nil,
		}, nil
	}
	
	bidOutputDTO := &bid_usecase.BidOutputDTO{
		Id: bidWinning.Id,
		UserId: bidWinning.UserId,
		AuctionId: bidWinning.AuctionId,
		Amount: bidWinning.Amount,
		Timestamp: bidWinning.Timestamp,
	}
	
	return &WinningInfoOutputDTO{
		Auction: auctionOutputDTO,
		Bid: bidOutputDTO,
	}, nil
}
