package auction

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/avelinoRSN/fullcycle-auction/configuration/logger"
	"github.com/avelinoRSN/fullcycle-auction/internal/entity/auction_entity"
	"github.com/avelinoRSN/fullcycle-auction/internal/internal_error"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string 							`bson:"_id"`
	ProductName string 							`bson:"product_name"`
	Category    string 							`bson:"category"`
	Description string 							`bson:"description"`
	UserId      string 							`bson:"user_id"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}

type AuctionRepository struct {
	Collection *mongo.Collection
	stopChan   chan struct{}
	wg         sync.WaitGroup
}

/**
 * NewAuctionRepository cria uma nova instância do repositório de leilões
 * e inicia a goroutine de fechamento automático
 * 
 * @param database - Conexão com o banco de dados MongoDB
 * @return *AuctionRepository - Instância do repositório configurada
 */
func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	repo := &AuctionRepository{
		Collection: database.Collection("auctions"),
		stopChan:   make(chan struct{}),
	}
	
	// Inicia a goroutine de fechamento automático
	repo.startAutoCloseRoutine(context.Background())
	
	return repo
}

/**
 * startAutoCloseRoutine inicia uma goroutine que verifica periodicamente
 * leilões vencidos e os fecha automaticamente
 * 
 * @param ctx - Contexto da aplicação
 */
func (r *AuctionRepository) startAutoCloseRoutine(ctx context.Context) {
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		
		checkInterval := getAuctionCheckInterval()
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()
		
		logger.Info("Auction auto-close routine started with interval: " + checkInterval.String())
		
		for {
			select {
			case <-ticker.C:
				if err := r.closeExpiredAuctions(ctx); err != nil {
					logger.Error("Error closing expired auctions", err)
				}
			case <-r.stopChan:
				logger.Info("Auction auto-close routine stopped")
				return
			}
		}
	}()
}

/**
 * closeExpiredAuctions verifica e fecha todos os leilões que já expiraram
 * 
 * @param ctx - Contexto da aplicação
 * @return error - Erro caso ocorra algum problema durante o fechamento
 */
func (r *AuctionRepository) closeExpiredAuctions(ctx context.Context) error {
	auctionDuration := getAuctionDuration()
	expirationTime := time.Now().Add(-auctionDuration)
	
	filter := bson.M{
		"status":    auction_entity.Active,
		"timestamp": bson.M{"$lt": expirationTime.Unix()},
	}
	
	update := bson.M{
		"$set": bson.M{"status": auction_entity.Completed},
	}
	
	result, err := r.Collection.UpdateMany(ctx, filter, update)
	if err != nil {
		return err
	}
	
	if result.ModifiedCount > 0 {
		logger.Info("Closed " + string(rune(result.ModifiedCount)) + " expired auctions")
	}
	
	return nil
}

/**
 * StopAutoCloseRoutine para a goroutine de fechamento automático
 * Deve ser chamado quando a aplicação for encerrada
 */
func (r *AuctionRepository) StopAutoCloseRoutine() {
	close(r.stopChan)
	r.wg.Wait()
}

/**
 * getAuctionDuration retorna a duração padrão de um leilão baseada
 * na variável de ambiente AUCTION_DURATION
 * 
 * @return time.Duration - Duração do leilão (padrão: 24 horas)
 */
func getAuctionDuration() time.Duration {
	durationStr := os.Getenv("AUCTION_DURATION")
	if durationStr == "" {
		return 24 * time.Hour // Padrão: 24 horas
	}
	
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		logger.Error("Invalid AUCTION_DURATION format, using default 24h", err)
		return 24 * time.Hour
	}
	
	return duration
}

/**
 * getAuctionCheckInterval retorna o intervalo de verificação de leilões
 * vencidos baseado na variável de ambiente AUCTION_CHECK_INTERVAL
 * 
 * @return time.Duration - Intervalo de verificação (padrão: 5 minutos)
 */
func getAuctionCheckInterval() time.Duration {
	intervalStr := os.Getenv("AUCTION_CHECK_INTERVAL")
	if intervalStr == "" {
		return 5 * time.Minute // Padrão: 5 minutos
	}
	
	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		logger.Error("Invalid AUCTION_CHECK_INTERVAL format, using default 5m", err)
		return 5 * time.Minute
	}
	
	return interval
}

/**
 * CreateAuction cria um novo leilão no banco de dados
 * 
 * @param ctx - Contexto da aplicação
 * @param auctionEntity - Entidade do leilão a ser criada
 * @return *internal_error.InternalError - Erro caso ocorra algum problema
 */
func (r *AuctionRepository) CreateAuction(ctx context.Context, 
	auctionEntity *auction_entity.Auction) *internal_error.InternalError{

    auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}

	_, err := r.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to create auction", err)
		return internal_error.NewInternalServerError("Error trying to create auction")
	}
	return nil
}

/**
 * UpdateAuctionStatus atualiza o status de um leilão específico
 * 
 * @param ctx - Contexto da aplicação
 * @param auctionId - ID do leilão a ser atualizado
 * @param status - Novo status do leilão
 * @return *internal_error.InternalError - Erro caso ocorra algum problema
 */
func (r *AuctionRepository) UpdateAuctionStatus(ctx context.Context, 
	auctionId string, status auction_entity.AuctionStatus) *internal_error.InternalError {
	
	filter := bson.M{"_id": auctionId}
	update := bson.M{"$set": bson.M{"status": status}}
	
	result, err := r.Collection.UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error("Error trying to update auction status", err)
		return internal_error.NewInternalServerError("Error trying to update auction status")
	}
	
	if result.MatchedCount == 0 {
		return internal_error.NewNotFoundError("Auction not found")
	}
	
	logger.Info("Auction " + auctionId + " status updated to " + fmt.Sprintf("%d", status))
	return nil
}

/**
 * FindExpiredAuctions encontra todos os leilões que já expiraram
 * 
 * @param ctx - Contexto da aplicação
 * @return []*auction_entity.Auction - Lista de leilões expirados
 * @return *internal_error.InternalError - Erro caso ocorra algum problema
 */
func (r *AuctionRepository) FindExpiredAuctions(ctx context.Context) ([]*auction_entity.Auction, *internal_error.InternalError) {
	auctionDuration := getAuctionDuration()
	expirationTime := time.Now().Add(-auctionDuration)
	
	filter := bson.M{
		"status":    auction_entity.Active,
		"timestamp": bson.M{"$lt": expirationTime.Unix()},
	}
	
	cursor, err := r.Collection.Find(ctx, filter)
	if err != nil {
		logger.Error("Error trying to find expired auctions", err)
		return nil, internal_error.NewInternalServerError("Error trying to find expired auctions")
	}
	defer cursor.Close(ctx)
	
	var auctionEntityMongos []AuctionEntityMongo
	if err := cursor.All(ctx, &auctionEntityMongos); err != nil {
		logger.Error("Error trying to decode expired auctions", err)
		return nil, internal_error.NewInternalServerError("Error trying to decode expired auctions")
	}
	
	var auctions []*auction_entity.Auction
	for _, auctionMongo := range auctionEntityMongos {
		auctions = append(auctions, &auction_entity.Auction{
			Id:          auctionMongo.Id,
			ProductName: auctionMongo.ProductName,
			Category:    auctionMongo.Category,
			Description: auctionMongo.Description,
			Condition:   auctionMongo.Condition,
			Status:      auctionMongo.Status,
			Timestamp:   time.Unix(auctionMongo.Timestamp, 0),
		})
	}
	
	return auctions, nil
}
