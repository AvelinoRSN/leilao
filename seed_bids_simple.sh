#!/bin/bash

# Script simples para criar lances de exemplo
# Usa IDs fixos baseados nos leilões existentes

echo " Iniciando seed de lances..."

# Verifica se a aplicação está rodando
if ! curl -s http://localhost:8085/auctions > /dev/null; then
    echo " Erro: A aplicação não está rodando na porta 8085"
    echo " Execute primeiro: go run cmd/auction/main.go"
    exit 1
fi

echo " Aplicação está rodando"

# IDs dos leilões (baseados nos leilões existentes)
AUCTION_1_ID="f3420cc2-8283-467b-a3ba-23811018dc85"  # iPhone 15 Pro Max
AUCTION_2_ID="1617c330-3aea-4043-a86b-0d6c0edbfd47"  # Teste

# Função para criar um lance
create_bid() {
    local user_id="$1"
    local auction_id="$2"
    local amount="$3"
    local description="$4"
    
    echo " Criando lance: $description - R$ $amount"
    
    response=$(curl -s -X POST "http://localhost:8085/bid" \
        -H "Content-Type: application/json" \
        -d "{
            \"user_id\": \"$user_id\",
            \"auction_id\": \"$auction_id\",
            \"amount\": $amount
        }")
    
    if [[ $response == *"201"* ]] || [[ $response == "" ]]; then
        echo " Lance criado com sucesso!"
    else
        echo " Erro ao criar lance:"
        echo "   Resposta: $response"
    fi
    echo ""
}

# Criando os lances
echo " Criando 4 lances de exemplo..."

# Lance 1: Usuário 1 no iPhone
create_bid "550e8400-e29b-41d4-a716-446655440001" "$AUCTION_1_ID" 4500.00 "João Silva no iPhone 15 Pro Max"

# Lance 2: Usuário 2 no iPhone (lance maior)
create_bid "550e8400-e29b-41d4-a716-446655440002" "$AUCTION_1_ID" 4800.00 "Maria Santos no iPhone 15 Pro Max"

# Lance 3: Usuário 3 no leilão de teste
create_bid "550e8400-e29b-41d4-a716-446655440003" "$AUCTION_2_ID" 1200.00 "Pedro Oliveira no leilão de teste"

# Lance 4: Usuário 4 no leilão de teste (lance maior)
create_bid "550e8400-e29b-41d4-a716-446655440004" "$AUCTION_2_ID" 1350.00 "Ana Costa no leilão de teste"

echo " Seed de lances concluído!"
echo ""
echo " Verificando lances criados..."

# Lista os lances do primeiro leilão
echo ""
echo " Lances no leilão do iPhone ($AUCTION_1_ID):"
curl -s "http://localhost:8085/bid/$AUCTION_1_ID" | head -c 500

echo ""
echo ""
echo " Lances no leilão de teste ($AUCTION_2_ID):"
curl -s "http://localhost:8085/bid/$AUCTION_2_ID" | head -c 500

echo ""
echo ""
echo " Vencedores dos leilões:"
echo " iPhone 15 Pro Max:"
curl -s "http://localhost:8085/auction/winner/$AUCTION_1_ID" | head -c 300

echo ""
echo ""
echo " Leilão de teste:"
curl -s "http://localhost:8085/auction/winner/$AUCTION_2_ID" | head -c 300

echo ""
echo ""
echo " Endpoints de lances disponíveis:"
echo "   POST /bid                    - Criar lance"
echo "   GET  /bid/:auctionId         - Listar lances de um leilão"
echo "   GET  /auction/winner/:auctionId - Buscar vencedor do leilão" 