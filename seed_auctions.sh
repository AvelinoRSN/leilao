#!/bin/bash

# Script para popular o banco de dados com leilões de exemplo
# Este script cria vários leilões usando a API

echo " Iniciando seed de leilões..."

# Verifica se a aplicação está rodando
if ! curl -s http://localhost:8085/auctions > /dev/null; then
    echo " Erro: A aplicação não está rodando na porta 8085"
    echo " Execute primeiro: go run cmd/auction/main.go"
    exit 1
fi

echo " Aplicação está rodando"

# Função para criar um leilão
create_auction() {
    local product_name="$1"
    local category="$2"
    local description="$3"
    local condition="$4"
    
    response=$(curl -s -X POST "http://localhost:8085/auctions" \
        -H "Content-Type: application/json" \
        -d "{
            \"product_name\": \"$product_name\",
            \"category\": \"$category\",
            \"description\": \"$description\",
            \"condition\": $condition
        }")
    
    if [[ $response == *"201"* ]] || [[ $response == "" ]]; then
        echo " Leilão criado: $product_name"
    else
        echo " Erro ao criar leilão: $product_name"
        echo "   Resposta: $response"
    fi
}

# Criando os leilões
echo "📦 Criando leilões..."

create_auction "iPhone 15 Pro Max" "Eletronicos" "iPhone 15 Pro Max 256GB em excelente estado, com todos os acessórios originais incluídos. Aparelho com apenas 3 meses de uso, sem arranhões ou defeitos." 0

create_auction "MacBook Air M2" "Computadores" "MacBook Air com chip M2, 8GB RAM, 256GB SSD. Produto completamente novo, lacrado, com garantia de fábrica." 0

create_auction "PlayStation 5" "Games" "PlayStation 5 usado por 6 meses, em ótimo estado. Inclui 2 controles DualSense e 3 jogos: God of War Ragnarök, Spider-Man 2 e Horizon Forbidden West." 1

create_auction "Samsung Galaxy S23" "Smartphones" "Samsung Galaxy S23 recondicionado pela Samsung, com 128GB de armazenamento. Produto testado e com garantia de 6 meses." 2

create_auction "Nike Air Jordan 1" "Calcados" "Nike Air Jordan 1 Retro High OG 'Chicago' em excelente estado. Tamanho 42, usado apenas algumas vezes, sem marcas de desgaste." 1

create_auction "iPad Pro 12.9" "Tablets" "iPad Pro 12.9 polegadas 5ª geração, 256GB, Wi-Fi + Cellular. Produto novo, ainda na caixa original com todos os acessórios." 0

create_auction "Canon EOS R5" "Cameras" "Câmera Canon EOS R5 mirrorless, corpo apenas. Usada profissionalmente por 1 ano, em perfeito estado de conservação." 1

create_auction "Apple Watch Series 9" "Smartwatches" "Apple Watch Series 9 GPS, 45mm, caixa de alumínio. Recondicionado pela Apple com garantia de 1 ano." 2

create_auction "Sony WH-1000XM5" "Audio" "Fones de ouvido Sony WH-1000XM5, cancelamento de ruído ativo. Produto novo, lacrado, com garantia internacional." 0

create_auction "Dell XPS 13" "Computadores" "Notebook Dell XPS 13, Intel i7, 16GB RAM, 512GB SSD. Usado por 2 anos, em bom estado, com alguns sinais de uso." 1

echo ""
echo " Seed concluído!"
echo " Verificando leilões criados..."

# Lista os leilões criados
curl -s "http://localhost:8085/auctions" | jq '.[] | {id: .id, product_name: .product_name, category: .category, condition: .condition}' 2>/dev/null || echo "💡 Instale o 'jq' para uma visualização mais bonita dos dados"

echo ""
echo " Endpoints disponíveis:"
echo "   GET  /auctions                    - Listar todos os leilões"
echo "   GET  /auctions?status=0           - Leilões ativos"
echo "   GET  /auctions?status=1           - Leilões completados"
echo "   GET  /auctions?category=Eletrônicos - Filtrar por categoria"
echo "   POST /auctions                    - Criar novo leilão"
echo "   GET  /auction/winner/:auctionId   - Buscar vencedor do leilão"
echo "   POST /bid                         - Criar lance"
echo "   GET  /bid/:auctionId              - Buscar lances por leilão"
echo "   GET  /user/:userId                - Buscar usuário por ID" 