#!/bin/bash

# Script para configurar o ambiente de desenvolvimento
# Cria o arquivo .env com as configurações padrão

echo " Configurando ambiente de desenvolvimento..."

# Verifica se o arquivo .env já existe
if [ -f ".env" ]; then
    echo "  Arquivo .env já existe. Deseja sobrescrever? (y/N)"
    read -r response
    if [[ ! "$response" =~ ^[Yy]$ ]]; then
        echo " Configuração cancelada."
        exit 0
    fi
fi

# Cria o arquivo .env
cat > .env << 'EOF'
# Database Configuration
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=auction_db

# Auction Configuration
AUCTION_DURATION=5m
AUCTION_CHECK_INTERVAL=5m

# Bid Configuration
BATCH_INSERT_INTERVAL=3m
MAX_BATCH_SIZE=5

# Server Configuration
SERVER_PORT=8085
EOF

echo " Arquivo .env criado com sucesso!"
echo " Configurações padrão:"
echo "   - Duração do leilão: 5m"
echo "   - Intervalo de verificação: 5m"
echo "   - MongoDB: localhost:27017"
echo "   - Porta da API: 8085"
echo ""
echo " Para desenvolvimento local, você pode ajustar estas configurações editando o arquivo .env" 