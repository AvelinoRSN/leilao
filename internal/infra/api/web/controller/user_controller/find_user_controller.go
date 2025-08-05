package user_controller

import (
	"context"
	"net/http"

	"github.com/avelinoRSN/fullcycle-auction/configuration/rest_err"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/user_usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserController struct {
	userUseCase user_usecase.UserUseCaseInterface
}

func NewUserController(userUseCase user_usecase.UserUseCaseInterface) *UserController{
	return &UserController{
		userUseCase: userUseCase,
	}
}

func (uc *UserController) FindUserById(c *gin.Context) {
	userId := c.Param("userId")

	if err := uuid.Validate(userId); err != nil {
		errRest :=  rest_err.NewBadRequestError("Invalid fileds", rest_err.Causes{
			Field: "user_id",
			Message: "Invalid UUID value",
		})
		c.JSON(errRest.Code, errRest)
		return
	}

	userData, err := uc.userUseCase.FindUserById(context.Background(), userId)
	if err != nil {
		errRest := rest_err.ConvertError(err)
		c.JSON(errRest.Code, errRest)
		return
	}
	c.JSON(http.StatusOK, userData)
		
}
