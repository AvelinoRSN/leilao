package bid_controller

import (
	"context"
	"net/http"

	"github.com/avelinoRSN/fullcycle-auction/configuration/rest_err"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/api/web/validation"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/bid_usecase"
	"github.com/gin-gonic/gin"
)

type BidController struct {
	BidUseCase bid_usecase.BidUseCaseInterface
}

func NewBidController(bidUseCase bid_usecase.BidUseCaseInterface) *BidController {
	return &BidController{
		BidUseCase: bidUseCase,
	}
}


func (ac *BidController) CreateBid(c *gin.Context) {
	var bidInputDTO bid_usecase.BidInputDTO
	if err := c.ShouldBindJSON(&bidInputDTO); err != nil {
		errRest := validation.ValidateError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	err := ac.BidUseCase.CreateBid(context.Background(), bidInputDTO)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.Status(http.StatusCreated)
}