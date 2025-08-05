# Sistema de Leilões

````

##  Funcionalidades

-  Criação de leilões
-  Sistema de lances
-  Fechamento automático
-  API REST
-  MongoDB integrado
-  Docker containerizado
-  Scripts de seed
-  Validações automáticas

Sistema completo de leilões em Go com API REST, MongoDB e Docker. Inclui criação de leilões, sistema de lances e fechamento automático.


### Opção 1: Desenvolvimento Local

```bash
# 1. Clone o projeto
git clone <repository-url>
cd leilao

# 2. Use o script automático (Recomendado)
./start_app.sh

# OU configure manualmente:
# 2.1. Configure o ambiente (Windows/Git Bash)
echo MONGODB_URI=mongodb://admin:password@localhost:27017 > .env
echo MONGODB_DATABASE=auction_db >> .env
echo AUCTION_DURATION=5m >> .env
echo AUCTION_CHECK_INTERVAL=5m >> .env
echo SERVER_PORT=8085 >> .env

# 2.2. Inicie o MongoDB
docker-compose up -d mongodb

# 2.3. Execute a aplicação Go
go run cmd/auction/main.go

# 3. A API estará disponível em http://localhost:8085
```

**Nota**: O comando `go run cmd/auction/main.go` é o ponto de entrada da aplicação.

##  Comandos Principais

### Executar a Aplicação

```bash
# Comando principal para executar a aplicação
go run cmd/auction/main.go
```

### Parar a Aplicação

```bash
# Pressione Ctrl+C no terminal onde a aplicação está rodando
# Ou mate o processo se necessário
netstat -ano | findstr :8085
taskkill //F //PID {PID}
```

##  Populando com Dados de Exemplo

### 1. Criar Leilões

```bash
# Execute o script de seed de leilões
./seed_auctions.sh
```

**Produtos criados:**

- iPhone 15 Pro Max (R$ 4.500+)
- MacBook Air M2 (R$ 12.000+)
- PlayStation 5 (R$ 3.500+)
- Samsung Galaxy S23 (R$ 2.500+)
- E mais 6 produtos...

### 2. Criar Lances

```bash
# Execute o script de seed de lances
./seed_bids_simple.sh
```

**Lances criados:**

- 4 lances em diferentes leilões
- Valores variados para testar o sistema
- Vencedores automáticos identificados

##  Endpoints da API

###  Leilões (Auctions)

#### `GET /auctions` - Listar Leilões

**Descrição**: Retorna todos os leilões cadastrados no sistema.

**Parâmetros de Query (opcionais):**

- `status`: Filtra por status do leilão
  - `0` = Ativo
  - `1` = Completado
- `category`: Filtra por categoria do produto
- `productName`: Filtra por nome do produto

**Exemplo de uso:**

```bash
# Listar todos os leilões
curl http://localhost:8085/auctions

# Leilões ativos apenas
curl http://localhost:8085/auctions?status=0

# Leilões da categoria Eletronicos
curl http://localhost:8085/auctions?category=Eletronicos

# Leilões com "iPhone" no nome
curl http://localhost:8085/auctions?productName=iPhone
```

**Resposta de sucesso (200):**

```json
[
  {
    "id": "f3420cc2-8283-467b-a3ba-23811018dc85",
    "product_name": "iPhone 15 Pro Max",
    "category": "Eletronicos",
    "description": "iPhone 256GB em excelente estado",
    "condition": 0,
    "status": 0,
    "timestamp": "2025-08-04T09:40:51Z"
  }
]
```

---

#### `POST /auctions` - Criar Leilão

**Descrição**: Cria um novo leilão no sistema.

**Corpo da requisição:**

```json
{
  "product_name": "iPhone 15 Pro Max",
  "category": "Eletronicos",
  "description": "iPhone 256GB em excelente estado",
  "condition": 0
}
```

**Campos obrigatórios:**

- `product_name`: Nome do produto (mínimo 1 caractere)
- `category`: Categoria do produto (mínimo 2 caracteres)
- `description`: Descrição do produto (mínimo 10 caracteres)
- `condition`: Condição do produto
  - `0` = Novo
  - `1` = Usado
  - `2` = Recondicionado

**Exemplo de uso:**

```bash
curl -X POST http://localhost:8085/auctions \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "iPhone 15 Pro Max",
    "category": "Eletronicos",
    "description": "iPhone 256GB em excelente estado",
    "condition": 0
  }'
```

**Resposta de sucesso (201):**

```json
{
  "id": "f3420cc2-8283-467b-a3ba-23811018dc85",
  "product_name": "iPhone 15 Pro Max",
  "category": "Eletronicos",
  "description": "iPhone 256GB em excelente estado",
  "condition": 0,
  "status": 0,
  "timestamp": "2025-08-04T09:40:51Z"
}
```

---

#### `GET /auction/winner/{auctionId}` - Buscar Vencedor do Leilão

**Descrição**: Retorna o lance vencedor de um leilão específico.

**Parâmetros de Path:**

- `auctionId`: ID único do leilão (UUID)

**Exemplo de uso:**

```bash
curl http://localhost:8085/auction/winner/f3420cc2-8283-467b-a3ba-23811018dc85
```

**Resposta de sucesso (200):**

```json
{
  "auction": {
    "id": "f3420cc2-8283-467b-a3ba-23811018dc85",
    "product_name": "iPhone 15 Pro Max",
    "status": 1
  },
  "bid": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "user_id": "550e8400-e29b-41d4-a716-446655440001",
    "auction_id": "f3420cc2-8283-467b-a3ba-23811018dc85",
    "amount": 4800.0,
    "timestamp": "2025-08-04T09:47:06Z"
  }
}
```

---

###  Lances (Bids)

#### `POST /bid` - Criar Lance

**Descrição**: Registra um novo lance em um leilão ativo.

**Corpo da requisição:**

```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440001",
  "auction_id": "f3420cc2-8283-467b-a3ba-23811018dc85",
  "amount": 4500.0
}
```

**Campos obrigatórios:**

- `user_id`: ID único do usuário (UUID válido)
- `auction_id`: ID único do leilão (UUID válido)
- `amount`: Valor do lance (deve ser maior que 0)

**Validações:**

- O leilão deve estar ativo (status = 0)
- O valor do lance deve ser maior que 0
- Os UUIDs devem ser válidos

**Exemplo de uso:**

```bash
curl -X POST http://localhost:8085/bid \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440001",
    "auction_id": "f3420cc2-8283-467b-a3ba-23811018dc85",
    "amount": 4500.00
  }'
```

**Resposta de sucesso (201):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "user_id": "550e8400-e29b-41d4-a716-446655440001",
  "auction_id": "f3420cc2-8283-467b-a3ba-23811018dc85",
  "amount": 4500.0,
  "timestamp": "2025-08-04T09:47:06Z"
}
```

---

#### `GET /bid/{auctionId}` - Listar Lances de um Leilão

**Descrição**: Retorna todos os lances registrados em um leilão específico.

**Parâmetros de Path:**

- `auctionId`: ID único do leilão (UUID)

**Exemplo de uso:**

```bash
curl http://localhost:8085/bid/f3420cc2-8283-467b-a3ba-23811018dc85
```

**Resposta de sucesso (200):**

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "user_id": "550e8400-e29b-41d4-a716-446655440001",
    "auction_id": "f3420cc2-8283-467b-a3ba-23811018dc85",
    "amount": 4500.0,
    "timestamp": "2025-08-04T09:47:06Z"
  },
  {
    "id": "550e8400-e29b-41d4-a716-446655440002",
    "user_id": "550e8400-e29b-41d4-a716-446655440002",
    "auction_id": "f3420cc2-8283-467b-a3ba-23811018dc85",
    "amount": 4800.0,
    "timestamp": "2025-08-04T09:47:06Z"
  }
]
```

---

###  Usuários (Users)

#### `GET /user/{userId}` - Buscar Usuário por ID

**Descrição**: Retorna informações de um usuário específico.

**Parâmetros de Path:**

- `userId`: ID único do usuário (UUID)

**Exemplo de uso:**

```bash
curl http://localhost:8085/user/550e8400-e29b-41d4-a716-446655440001
```

**Resposta de sucesso (200):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "name": "João Silva",
  "email": "joao@email.com"
}
```

---

###  Códigos de Status HTTP

| Código | Descrição                                        |
| ------ | ------------------------------------------------ |
| 200    | OK - Requisição bem-sucedida                     |
| 201    | Created - Recurso criado com sucesso             |
| 400    | Bad Request - Dados inválidos                    |
| 404    | Not Found - Recurso não encontrado               |
| 500    | Internal Server Error - Erro interno do servidor |

###  Exemplos de Erros

**Erro de validação (400):**

```json
{
  "message": "Error trying to validate auction status param",
  "error": "bad_request",
  "code": 400,
  "causes": null
}
```

**Erro interno (500):**

```json
{
  "message": "Error trying to create auction",
  "error": "internal_server_error",
  "code": 500,
  "causes": null
}
```

##  Testando a API

### 1. Verificar se está funcionando

```bash
curl http://localhost:8085/auctions
```

### 2. Criar um leilão

```bash
curl -X POST http://localhost:8085/auctions \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Teste",
    "category": "Teste",
    "description": "Produto de teste com mais de 10 caracteres",
    "condition": 0
  }'
```

### 3. Criar um lance

```bash
curl -X POST http://localhost:8085/bid \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440001",
    "auction_id": "ID_DO_LEILAO",
    "amount": 1000.00
  }'
```

##  Valores de Condição

| Valor | Condição       |
| ----- | -------------- |
| 0     | Novo           |
| 1     | Usado          |
| 2     | Recondicionado |

##  Comandos Docker Úteis

```bash
# Iniciar tudo
docker-compose up

# Iniciar em background
docker-compose up -d

# Parar tudo
docker-compose down

# Ver logs
docker-compose logs -f

# Rebuild e iniciar
docker-compose up --build
```

##  Configuração

### Variáveis de Ambiente (.env)

```bash
MONGODB_URI=mongodb://admin:password@localhost:27017
MONGODB_DATABASE=auction_db
AUCTION_DURATION=5m
AUCTION_CHECK_INTERVAL=5m
SERVER_PORT=8085
```

##  Troubleshooting

### Problema: Porta 8085 em uso

```bash
# Encontre o processo
netstat -ano | findstr :8085

# Mate o processo
taskkill //F //PID {PID}
```

### Problema: Arquivo .env não é criado

```bash
# Crie manualmente (Windows/Git Bash)
echo MONGODB_URI=mongodb://admin:password@localhost:27017 > .env
echo MONGODB_DATABASE=auction_db >> .env
echo AUCTION_DURATION=5m >> .env
echo AUCTION_CHECK_INTERVAL=5m >> .env
echo SERVER_PORT=8085 >> .env
```

### Problema: MongoDB não conecta

```bash
# Verifique se está rodando
docker ps | grep mongodb

# Reinicie se necessário
docker-compose restart mongodb
```

### Problema: Erro de compilação

```bash
# Limpe o cache
go clean -cache

# Atualize dependências
go mod tidy
```

```

##  Estrutura do Projeto

```

leilao/
├── cmd/auction/ # Ponto de entrada
├── internal/
│ ├── entity/ # Entidades (Auction, Bid, User)
│ ├── usecase/ # Casos de uso
│ └── infra/ # API e Database
├── configuration/ # Configurações
├── seed_auctions.sh # Script de leilões
├── seed_bids_simple.sh # Script de lances
└── docker-compose.yml # Docker

````

## Funcionalidades

- Criação de leilões
- Sistema de lances
- Fechamento automático
- API REST completa
- MongoDB integrado
- Docker containerizado
- Scripts de seed
- Validações automáticas

## Executar Testes
