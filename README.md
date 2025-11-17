# Auto Message Sender

## Proje Özeti

Bu proje, veritabanındaki henüz gönderilmemiş mesajları otomatik olarak çeken ve gönderen bir sistemdir.  
Gönderilen mesajlar Redis'e cache'lenir ve sistem 2 dakikada bir en fazla 2 mesaj gönderir.  
Karakter limiti aşılan mesajlar gönderilmez ve loglanır.

## Gereksinimler
- Docker & Docker Compose
- Go 1.24+
- PostgreSQL ve Redis (Docker Compose ile otomatik)

## Kurulum ve Çalıştırma

- Projeyi klonlayın ve dizine girin:

( ```bash
git clone <repo-link>
cd auto-message-sender )

- .env Dosyasını Oluşturun ve Gerekli Değerleri Girin

( POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=messages_db
REDIS_ADDR=redis:6379
REDIS_PASSWORD=
WEBHOOK_URL=<webhook.site url>
SERVER_PORT=8081
CHAR_LIMIT=160 )

- Docker Compose ile projeyi Ayağa Kaldırın

docker-compose up --build

## Kullanım

- Scheduler’ı başlatmak, durdurmak veya gönderilen mesajları listelemek için aşağıdaki servisleri kullanabilirsiniz:

POST /api/start
POST /api/stop
GET /api/sent-messages

## Loglar ve Redis

- Uygulama logları terminalden takip edilebilir.

( docker logs -f auto-message-sender )

- Redis cache kontrolü için:

( docker-compose exec redis redis-cli
KEYS *
GET <messageID> )

- Mesaj karakter limiti aşıldığında log mesajı görüntülenir:

( Message <ID> skipped — content exceeds character limit (n/160) )

