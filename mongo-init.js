// Script de inicialização do MongoDB
// Cria o banco de dados e configura as permissões

// Conecta ao banco de dados admin
db = db.getSiblingDB("admin");

// Cria o banco de dados de leilões
db = db.getSiblingDB("auction_db");

// Cria coleções necessárias
db.createCollection("auctions");
db.createCollection("bids");
db.createCollection("users");

// Cria índices para melhor performance
db.auctions.createIndex({ status: 1 });
db.auctions.createIndex({ timestamp: 1 });
db.auctions.createIndex({ category: 1 });
db.auctions.createIndex({ product_name: 1 });

db.bids.createIndex({ auction_id: 1 });
db.bids.createIndex({ timestamp: 1 });
db.bids.createIndex({ user_id: 1 });

db.users.createIndex({ _id: 1 });

print("MongoDB inicializado com sucesso!");
print("Banco de dados: auction_db");
print("Coleções criadas: auctions, bids, users");
