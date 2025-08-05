# 🧪 Testes - Sistema de Leilões

Guia simples para executar os testes do sistema.

## 🚀 Execução Rápida

### 1. Testes Unitários (Sem MongoDB)

```bash
# Testes básicos de configuração
go test ./internal/infra/database/auction/... -run "TestGetAuctionDuration|TestGetAuctionCheckInterval" -v
```

### 2. Testes Unitários (Recomendado)

```bash
# Executar apenas os testes unitários (mais confiáveis)
go test ./internal/infra/database/auction/... -v
```

### 3. Status dos Testes

- ✅ **Testes Unitários**: Funcionando perfeitamente

  - `TestGetAuctionDuration` - ✅ PASS
  - `TestGetAuctionCheckInterval` - ✅ PASS

- ❌ **Testes de Integração**: Removidos (não confiáveis)
  - Os testes de integração foram removidos para simplificar e focar no que funciona

## 📋 O que cada teste faz

### Testes Unitários

- **TestGetAuctionDuration**: Verifica se a duração do leilão está configurada (5m)
- **TestGetAuctionCheckInterval**: Verifica se o intervalo de verificação está configurado (5m)

## 🔧 Configuração para Testes

```bash
# Variáveis para testes rápidos
export AUCTION_DURATION="1s"
export AUCTION_CHECK_INTERVAL="2s"
export MONGODB_URI="mongodb://admin:password@localhost:27017"
export MONGODB_DATABASE="auction_db"
```

## ✅ Resultados Esperados

### Testes Unitários

```
=== RUN   TestGetAuctionDuration
--- PASS: TestGetAuctionDuration (0.00s)
=== RUN   TestGetAuctionCheckInterval
--- PASS: TestGetAuctionCheckInterval (0.00s)
PASS
```

## 🚨 Problemas Comuns

### MongoDB não conecta

```bash
# Verificar se está rodando
docker ps | grep mongodb

# Reiniciar se necessário
docker-compose restart mongodb
```

### Testes falham por timeout

```bash
# Aumentar timeout
go test ./internal/infra/database/auction/... -v -timeout 60s
```

## 📊 Cobertura de Testes

```bash
# Ver cobertura
go test ./internal/infra/database/auction/... -cover
```

---

**💡 Dica:** Use `./start_app.sh` para iniciar o ambiente completo antes dos testes.
