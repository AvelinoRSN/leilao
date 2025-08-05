package auction_controller

import (
	"context"
	"net/http"

	"github.com/avelinoRSN/fullcycle-auction/configuration/rest_err"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/api/web/validation"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/auction_usecase"
	"github.com/gin-gonic/gin"
)

type AuctionController struct {
	auctionUseCase auction_usecase.AuctionUseCaseInterface
}

func NewAuctionController(auctionUseCase auction_usecase.AuctionUseCaseInterface) *AuctionController {
	return &AuctionController{
		auctionUseCase: auctionUseCase,
	}
}

func (ac *AuctionController) CreateAuction(c *gin.Context) {
	var auctionInputDTO auction_usecase.AuctionInputDTO
	if err := c.ShouldBindJSON(&auctionInputDTO); err != nil {
		errRest := validation.ValidateError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	err := ac.auctionUseCase.CreateAuction(context.Background(), auctionInputDTO)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.Status(http.StatusCreated)
}