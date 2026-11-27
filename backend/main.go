package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	importingUploads := len(os.Args) == 2 && os.Args[1] == "import-uploads"
	var secret []byte
	if !importingUploads {
		var err error
		secret, err = loadJWTSecret()
		if err != nil {
			log.Fatal(err)
		}
	}
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		log.Fatal("DATABASE_URL must be set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := connectDB(ctx, dbURL)
	cancel()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	log.Println("database connected")

	// применяем новые SQL-миграции (папка migrations/)
	mctx, mcancel := context.WithTimeout(context.Background(), time.Minute)
	directDBURL := strings.TrimSpace(os.Getenv("DATABASE_URL_UNPOOLED"))
	err = runStartupMigrations(mctx, pool, directDBURL)
	mcancel()
	if err != nil {
		log.Fatalf("migrations: %v", err)
	}
	if importingUploads {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		count, err := importUploads(ctx, pool, os.Stdin)
		if err != nil {
			log.Fatalf("import uploads: %v", err)
		}
		log.Printf("images imported: %d", count)
		return
	}

	uploadsDir := os.Getenv("UPLOADS_DIR")
	if uploadsDir == "" {
		uploadsDir = "uploads"
	}
	var uploadsDB *pgxpool.Pool
	if os.Getenv("UPLOADS_STORAGE") == "postgres" {
		uploadsDB = pool
		uploadsDir = ""
	} else if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		log.Fatalf("uploads dir: %v", err)
	}

	// демо-данные для приёмки: SEED_DEMO=true, заполняет только пустую базу
	if os.Getenv("SEED_DEMO") == "true" {
		sctx, scancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := seedDemoData(sctx, pool, uploadsDir)
		scancel()
		if err != nil {
			log.Fatalf("%v", err)
		}
	}

	api := &API{
		uploadsDir: uploadsDir,
		uploadsDB:  uploadsDB,
		products:   NewProductStore(pool),
		categories: NewCategoryStore(pool),
		orders:     NewOrderStore(pool),
		admins:     NewAdminStore(pool),
		notifier:   NewNotifier(),
		jwtSecret:  secret,
		partners:   NewPartnerStore(pool),
		content:    NewContentStore(pool),
	}

	if !api.notifier.Enabled() {
		log.Println("telegram notifications are disabled (set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID)")
	}

	if err := api.seedAdmin(); err != nil {
		log.Fatal(err)
	}

	// ограничения частоты: заявки и попытки входа
	orderLimiter := newRateLimiter(5, time.Minute)
	loginLimiter := newRateLimiter(10, time.Minute)
	passwordLimiter := newRateLimiter(5, time.Minute)

	mux := http.NewServeMux()

	// ---- публичные ----
	mux.HandleFunc("GET /api/products", api.listProducts)
	mux.HandleFunc("GET /api/products/{id}", api.getProduct)
	mux.HandleFunc("GET /api/categories", api.listCategories)
	mux.HandleFunc("POST /api/orders", orderLimiter.wrap(api.createOrder))

	// ---- вход и выход админа ----
	mux.HandleFunc("POST /api/admin/auth/login", loginLimiter.wrap(api.login))
	mux.HandleFunc("POST /api/admin/auth/logout", api.requireAuth(api.logout))
	mux.HandleFunc("GET /api/admin/accounts", api.requireAuth(api.listAdminAccounts))
	mux.HandleFunc("POST /api/admin/accounts", api.requireAuth(api.createAdminAccount))
	mux.HandleFunc("DELETE /api/admin/accounts/{id}", api.requireAuth(api.deleteAdminAccount))

	// ---- картинки ----
	mux.HandleFunc("POST /api/admin/uploads", api.requireAuth(api.adminUpload))
	if uploadsDB != nil {
		mux.HandleFunc("GET /uploads/{name}", api.serveStoredUpload)
	} else {
		mux.Handle("GET /uploads/", uploadsHandler(uploadsDir))
	}

	// ---- админские: товары ----
	mux.HandleFunc("GET /api/admin/products", api.requireAuth(api.adminListProducts))
	mux.HandleFunc("GET /api/admin/products/{id}", api.requireAuth(api.adminGetProduct))
	mux.HandleFunc("POST /api/admin/products", api.requireAuth(api.adminCreateProduct))
	mux.HandleFunc("PUT /api/admin/products/{id}", api.requireAuth(api.adminUpdateProduct))
	mux.HandleFunc("DELETE /api/admin/products/{id}", api.requireAuth(api.adminDeleteProduct))

	// ---- админские: категории ----
	mux.HandleFunc("GET /api/admin/categories", api.requireAuth(api.adminListCategories))
	mux.HandleFunc("GET /api/admin/categories/{id}", api.requireAuth(api.adminGetCategory))
	mux.HandleFunc("POST /api/admin/categories", api.requireAuth(api.adminCreateCategory))
	mux.HandleFunc("PUT /api/admin/categories/{id}", api.requireAuth(api.adminUpdateCategory))
	mux.HandleFunc("DELETE /api/admin/categories/{id}", api.requireAuth(api.adminDeleteCategory))

	// ---- админские: интеграции ----
	mux.HandleFunc("GET /api/admin/integrations/telegram/status", api.requireAuth(api.adminTelegramStatus))
	mux.HandleFunc("POST /api/telegram/webhook", api.telegramWebhook)
	mux.HandleFunc("GET /api/admin/profile/telegram", api.requireAuth(api.profileTelegram))
	mux.HandleFunc("POST /api/admin/profile/telegram", api.requireAuth(api.startTelegramLink))
	mux.HandleFunc("DELETE /api/admin/profile/telegram", api.requireAuth(api.unlinkTelegram))

	// ---- админские: заявки ----
	mux.HandleFunc("GET /api/admin/orders", api.requireAuth(api.adminListOrders))
	mux.HandleFunc("GET /api/admin/orders/{id}", api.requireAuth(api.adminGetOrder))
	mux.HandleFunc("PATCH /api/admin/orders/{id}", api.requireAuth(api.adminUpdateOrderStatus))
	mux.HandleFunc("POST /api/admin/orders/{id}/notify", api.requireAuth(api.adminNotifyOrder))

	// ---- контент сайта ----
	mux.HandleFunc("GET /api/content", api.getContent)
	mux.HandleFunc("GET /api/admin/content", api.requireAuth(api.adminGetContent))
	mux.HandleFunc("PUT /api/admin/content", api.requireAuth(api.adminPutContent))

	// ---- профиль администратора ----
	mux.HandleFunc("GET /api/admin/profile", api.requireAuth(api.adminGetProfile))
	mux.HandleFunc("PUT /api/admin/profile", api.requireAuth(api.adminUpdateProfile))
	mux.HandleFunc("PUT /api/admin/profile/password", passwordLimiter.wrap(api.requireAuth(api.adminChangePassword)))
	mux.HandleFunc("GET /api/admin/profile/sessions", api.requireAuth(api.adminListSessions))
	mux.HandleFunc("DELETE /api/admin/profile/sessions/others", api.requireAuth(api.adminRevokeOtherSessions))

	// ---- партнёры ----
	mux.HandleFunc("GET /api/partners", api.listPartners)
	mux.HandleFunc("GET /api/admin/partners", api.requireAuth(api.adminListPartners))
	mux.HandleFunc("GET /api/admin/partners/{id}", api.requireAuth(api.adminGetPartner))
	mux.HandleFunc("POST /api/admin/partners", api.requireAuth(api.adminCreatePartner))
	mux.HandleFunc("PUT /api/admin/partners/{id}", api.requireAuth(api.adminUpdatePartner))
	mux.HandleFunc("DELETE /api/admin/partners/{id}", api.requireAuth(api.adminDeletePartner))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      logging(cors(loadCORSOrigins(), mux)),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
