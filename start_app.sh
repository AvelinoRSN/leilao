#!/bin/bash

echo "🚀 Iniciando Sistema de Leilões..."

# 1. Parar containers existentes
echo "📦 Parando containers existentes..."
docker-compose down


# 2. Criar arquivo .env
echo "⚙️  Criando arquivo .env..."
echo MONGODB_URI=mongodb://admin:password@localhost:27017 > .env
echo MONGODB_DATABASE=auction_db >> .env
echo AUCTION_DURATION=5m >> .env
echo AUCTION_CHECK_INTERVAL=5m >> .env
echo SERVER_PORT=8085 >> .env

# 3. Iniciar MongoDB
echo "🗄️  Iniciando MongoDB..."
docker-compose up -d mongodb

# 4. Aguardar MongoDB inicializar
echo "⏳ Aguardando MongoDB inicializar..."
sleep 5

# 5. Executar aplicação
echo "🚀 Iniciando aplicação Go..."
echo "✅ Sistema pronto! Acesse: http://localhost:8085"
echo "📋 Para testar: curl http://localhost:8085/auctions"
echo ""
echo "Pressione Ctrl+C para parar a aplicação"

go run cmd/auction/main.go 