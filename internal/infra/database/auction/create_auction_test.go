package auction

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

/**
 * TestGetAuctionDuration testa a função de obter duração do leilão
 *
 * Este teste verifica se as variáveis de ambiente são lidas corretamente
 */
func TestGetAuctionDuration(t *testing.T) {
	// Testa com variável de ambiente definida
	os.Setenv("AUCTION_DURATION", "2h")
	duration := getAuctionDuration()
	assert.Equal(t, 2*time.Hour, duration)
	
	// Testa com variável de ambiente inválida
	os.Setenv("AUCTION_DURATION", "invalid")
	duration = getAuctionDuration()
	assert.Equal(t, 24*time.Hour, duration) // Deveria usar o valor padrão
	
	// Testa sem variável de ambiente
	os.Unsetenv("AUCTION_DURATION")
	duration = getAuctionDuration()
	assert.Equal(t, 24*time.Hour, duration) // Deveria usar o valor padrão
}

/**
 * TestGetAuctionCheckInterval testa a função de obter intervalo de verificação
 * 
 * Este teste verifica se as variáveis de ambiente são lidas corretamente
 */
func TestGetAuctionCheckInterval(t *testing.T) {
	// Testa com variável de ambiente definida
	os.Setenv("AUCTION_CHECK_INTERVAL", "1m")
	interval := getAuctionCheckInterval()
	assert.Equal(t, 1*time.Minute, interval)
	
	// Testa com variável de ambiente inválida
	os.Setenv("AUCTION_CHECK_INTERVAL", "invalid")
	interval = getAuctionCheckInterval()
	assert.Equal(t, 5*time.Minute, interval) // Deveria usar o valor padrão
	
	// Testa sem variável de ambiente
	os.Unsetenv("AUCTION_CHECK_INTERVAL")
	interval = getAuctionCheckInterval()
	assert.Equal(t, 5*time.Minute, interval) // Deveria usar o valor padrão
} 