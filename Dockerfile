# Build stage
FROM golang:1.23-alpine AS builder

# Instala dependências necessárias
RUN apk add --no-cache git

# Define o diretório de trabalho
WORKDIR /app

# Copia os arquivos de dependências
COPY go.mod go.sum ./

# Baixa as dependências
RUN go mod download

# Copia o código fonte
COPY . .

# Compila a aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/auction

# Runtime stage
FROM alpine:latest

# Instala ca-certificates para HTTPS
RUN apk --no-cache add ca-certificates

# Define o diretório de trabalho
WORKDIR /root/

# Copia o binário compilado
COPY --from=builder /app/main .

# Copia o arquivo de configuração
COPY --from=builder /app/.env .

# Expõe a porta da aplicação
EXPOSE 8085

# Comando para executar a aplicação
CMD ["./main"] 