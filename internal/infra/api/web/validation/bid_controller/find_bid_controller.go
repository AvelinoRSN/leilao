package bid_controller

import (
	"context"
	"net/http"

	"github.com/avelinoRSN/fullcycle-auction/configuration/rest_err"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (bd *BidController) FindBidByAuctionId(c *gin.Context) {
	auctionId := c.Param("auctionId")

	if err := uuid.Validate(auctionId); err != nil {
		errRest :=  rest_err.NewBadRequestError("Invalid fileds", rest_err.Causes{
			Field: "auctionId",
			Message: "Invalid UUID value",
		})
		c.JSON(errRest.Code, errRest)
		return
	}

	bidOutputDTO, err := bd.BidUseCase.FindBidByAuctionId(context.Background(), auctionId)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.JSON(http.StatusOK, bidOutputDTO)
}
