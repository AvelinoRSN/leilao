package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/avelinoRSN/fullcycle-auction/configuration/database/mongodb"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/api/web/controller/auction_controller"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/api/web/controller/user_controller"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/api/web/validation/bid_controller"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/database/auction"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/database/bid"
	"github.com/avelinoRSN/fullcycle-auction/internal/infra/database/user"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/auction_usecase"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/bid_usecase"
	"github.com/avelinoRSN/fullcycle-auction/internal/usecase/user_usecase"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	ctx := context.Background()

	// Tenta carregar o arquivo .env, mas não falha se não encontrar
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: Could not load .env file, using environment variables:", err)
	}

	database, err := mongodb.NewMongoDBConnection(ctx)
	if err != nil {
		log.Fatal(err.Error())
		return
	}

	userController, bidController, auctionController, auctionRepository := initDependencies(database)

	router := gin.Default()
	
	// Rotas de auction
	router.GET("/auctions", auctionController.FindAuctions)
	router.POST("/auctions", auctionController.CreateAuction)
	router.GET("/auction/winner/:auctionId", auctionController.FindWinningBidByAuctionId)
	
	// Rotas de bid
	router.POST("/bid", bidController.CreateBid)
	router.GET("/bid/:auctionId", bidController.FindBidByAuctionId)
	
	// Rotas de user
	router.GET("/user/:userId", userController.FindUserById)

	// Configura graceful shutdown
	setupGracefulShutdown(auctionRepository)

	router.Run(":8085")
}

/**
 * setupGracefulShutdown configura o graceful shutdown da aplicação
 * para parar a goroutine de fechamento automático de leilões
 * 
 * @param auctionRepository - Repositório de leilões
 */
func setupGracefulShutdown(auctionRepository *auction.AuctionRepository) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-c
		log.Println("Shutting down gracefully...")
		auctionRepository.StopAutoCloseRoutine()
		os.Exit(0)
	}()
}

func initDependencies(database *mongo.Database) (
	userController *user_controller.UserController,
	bidController *bid_controller.BidController,
	auctionController *auction_controller.AuctionController,
	auctionRepository *auction.AuctionRepository) {

	// Inicializa repositórios
	auctionRepository = auction.NewAuctionRepository(database)
	bidRepository := bid.NewBidRepository(database, auctionRepository)
	userRepository := user.NewUserRepositiry(database)


	// Inicializa controladores
	userController = user_controller.NewUserController(user_usecase.NewUserUseCase(userRepository))
	auctionController = auction_controller.NewAuctionController(auction_usecase.NewAuctionUseCase(auctionRepository, bidRepository))
	bidController = bid_controller.NewBidController(bid_usecase.NewBidUseCase(bidRepository))
	
	return userController, bidController, auctionController, auctionRepository
}

