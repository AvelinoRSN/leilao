#!/bin/bash

# Script para criar lances de exemplo na API
# Este script cria 4 lances usando a API

echo " Iniciando seed de lances..."

# Verifica se a aplicação está rodando
if ! curl -s http://localhost:8085/auctions > /dev/null; then
    echo " Erro: A aplicação não está rodando na porta 8085"
    echo " Execute primeiro: go run cmd/auction/main.go"
    exit 1
fi

echo "✅ Aplicação está rodando"

# Função para criar um lance
create_bid() {
    local user_id="$1"
    local auction_id="$2"
    local amount="$3"
    local description="$4"
    
    response=$(curl -s -X POST "http://localhost:8085/bid" \
        -H "Content-Type: application/json" \
        -d "{
            \"user_id\": \"$user_id\",
            \"auction_id\": \"$auction_id\",
            \"amount\": $amount
        }")
    
    if [[ $response == *"201"* ]] || [[ $response == "" ]]; then
        echo " Lance criado: $description - R$ $amount"
    else
        echo " Erro ao criar lance: $description"
        echo "   Resposta: $response"
    fi
}

# Obtém IDs de leilões existentes
echo " Obtendo IDs de leilões existentes..."

# Busca o primeiro leilão (iPhone)
auction1_response=$(curl -s "http://localhost:8085/auctions?category=Eletronicos" | head -c 200)
auction1_id=$(echo "$auction1_response" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

# Busca o segundo leilão (MacBook)
auction2_response=$(curl -s "http://localhost:8085/auctions?category=Computadores" | head -c 200)
auction2_id=$(echo "$auction2_response" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

if [[ -z "$auction1_id" ]] || [[ -z "$auction2_id" ]]; then
    echo " Erro: Não foi possível obter IDs de leilões"
    echo " Execute primeiro: ./seed_auctions.sh"
    exit 1
fi

echo " Leilão 1 (iPhone): $auction1_id"
echo " Leilão 2 (MacBook): $auction2_id"

# Criando os lances
echo " Criando lances..."

# Lance 1: Usuário 1 no iPhone
create_bid "550e8400-e29b-41d4-a716-446655440001" "$auction1_id" 4500.00 "João Silva no iPhone 15 Pro Max"

# Lance 2: Usuário 2 no iPhone (lance maior)
create_bid "550e8400-e29b-41d4-a716-446655440002" "$auction1_id" 4800.00 "Maria Santos no iPhone 15 Pro Max"

# Lance 3: Usuário 3 no MacBook
create_bid "550e8400-e29b-41d4-a716-446655440003" "$auction2_id" 12000.00 "Pedro Oliveira no MacBook Air M2"

# Lance 4: Usuário 4 no MacBook (lance maior)
create_bid "550e8400-e29b-41d4-a716-446655440004" "$auction2_id" 13500.00 "Ana Costa no MacBook Air M2"

echo ""
echo " Seed de lances concluído!"
echo " Verificando lances criados..."

# Lista os lances do primeiro leilão
echo ""
echo " Lances no leilão do iPhone:"
curl -s "http://localhost:8085/bid/$auction1_id" | jq '.[] | {user_id: .user_id, amount: .amount, timestamp: .timestamp}' 2>/dev/null || echo "💡 Instale o 'jq' para uma visualização mais bonita dos dados"

echo ""
echo " Lances no leilão do MacBook:"
curl -s "http://localhost:8085/bid/$auction2_id" | jq '.[] | {user_id: .user_id, amount: .amount, timestamp: .timestamp}' 2>/dev/null || echo "💡 Instale o 'jq' para uma visualização mais bonita dos dados"

echo ""
echo " Vencedores dos leilões:"
echo " iPhone 15 Pro Max:"
curl -s "http://localhost:8085/auction/winner/$auction1_id" | jq '.bid | {user_id: .user_id, amount: .amount}' 2>/dev/null || echo "💡 Instale o 'jq' para uma visualização mais bonita dos dados"

echo ""
echo " MacBook Air M2:"
curl -s "http://localhost:8085/auction/winner/$auction2_id" | jq '.bid | {user_id: .user_id, amount: .amount}' 2>/dev/null || echo "💡 Instale o 'jq' para uma visualização mais bonita dos dados"

echo ""
echo " Endpoints de lances disponíveis:"
echo "   POST /bid                    - Criar lance"
echo "   GET  /bid/:auctionId         - Listar lances de um leilão"
echo "   GET  /auction/winner/:auctionId - Buscar vencedor do leilão" 