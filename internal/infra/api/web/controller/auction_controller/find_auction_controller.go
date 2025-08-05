package auction_controller

import (
	"context"
	"net/http"
	"strconv"

	"github.com/avelinoRSN/fullcycle-auction/configuration/rest_err"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/auction_usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (ac *AuctionController) FindAuctionById(c *gin.Context) {
	auctionId := c.Param("auctionId")

	if err := uuid.Validate(auctionId); err != nil {
		errRest :=  rest_err.NewBadRequestError("Invalid fileds", rest_err.Causes{
			Field: "auctionId",
			Message: "Invalid UUID value",
		})
		c.JSON(errRest.Code, errRest)
		return
	}

	auctionData, err := ac.auctionUseCase.FindAuctionById(context.Background(), auctionId)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.JSON(http.StatusOK, auctionData)
}

func (ac *AuctionController) FindAuctions(c *gin.Context) {
	status := c.Query("status")
	category := c.Query("category")
	productName := c.Query("productName")

	// Se status não foi fornecido, usar -1 para indicar "todos os status"
	var statusNumber int = -1
	if status != "" {
		var errConv error
		statusNumber, errConv = strconv.Atoi(status)
		if errConv != nil {
			errRest := rest_err.NewBadRequestError("Error trying to validate auction status param")
			c.JSON(errRest.Code, errRest)
			return
		}
	}
	
	auctions, err := ac.auctionUseCase.FindAuctions(context.Background(), 
		auction_usecase.AuctionStatus(statusNumber), category, productName)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.JSON(http.StatusOK, auctions)

}

func (ac *AuctionController) FindWinningBidByAuctionId(c *gin.Context) {
	auctionId := c.Param("auctionId")

	if err := uuid.Validate(auctionId); err != nil {
		errRest :=  rest_err.NewBadRequestError("Invalid fileds", rest_err.Causes{
			Field: "auctionId",
			Message: "Invalid UUID value",
		})
		c.JSON(errRest.Code, errRest)
		return
	}

	auctionData, err := ac.auctionUseCase.FindWinningBidByAuctionId(context.Background(), auctionId)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.JSON(http.StatusOK, auctionData)
}

