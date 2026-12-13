package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"halumart/backend/internal/config"
	"halumart/backend/internal/handler"
	"halumart/backend/internal/middleware"
	"halumart/backend/internal/repository"
	"halumart/backend/internal/service"
	"halumart/backend/internal/ws"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("service", "halumart-api").Logger()
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer pool.Close()

	// Redis & Real-Time WebSocket Hub
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	defer rdb.Close()

	chatHub := ws.NewChatHub(rdb, logger)
	go chatHub.SubscribeRedis(ctx)

	// Repositories
	authRepo := repository.NewAuthRepository(pool)
	walletRepo := repository.NewWalletRepository(pool)
	catalogRepo := repository.NewCatalogRepository(pool)
	accountRepo := repository.NewAccountRepository(pool)
	cartCheckoutRepo := repository.NewCartCheckoutRepository(pool)
	orderRepo := repository.NewOrderRepository(pool)
	sellerRepo := repository.NewSellerRepository(pool)
	adminRepo := repository.NewAdminRepository(pool)
	chatRepo := repository.NewChatRepository(pool)

	// Services
	authSvc := service.NewAuthService(authRepo, cfg)
	walletSvc := service.NewWalletService(walletRepo)
	catalogSvc := service.NewCatalogService(catalogRepo)
	accountSvc := service.NewAccountService(accountRepo)
	cartCheckoutSvc := service.NewCartCheckoutService(cartCheckoutRepo)
	orderSvc := service.NewOrderService(orderRepo)
	sellerSvc := service.NewSellerService(sellerRepo)
	adminSvc := service.NewAdminService(adminRepo)
	chatSvc := service.NewChatService(chatRepo, chatHub)

	// Handlers
	healthH := handler.NewHealthHandler(pool)
	authH := handler.NewAuthHandler(authSvc, cfg)
	walletH := handler.NewWalletHandler(walletSvc)
	catalogH := handler.NewCatalogHandler(catalogSvc)
	accountH := handler.NewAccountHandler(accountSvc)
	cartH := handler.NewCartCheckoutHandler(cartCheckoutSvc)
	orderH := handler.NewOrderHandler(orderSvc)
	sellerH := handler.NewSellerHandler(sellerSvc)
	adminH := handler.NewAdminHandler(adminSvc)
	chatH := handler.NewChatHandler(chatSvc, chatHub, pool, cfg.JWTAccessSecret)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "Idempotency-Key"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(api chi.Router) {
		// Health
		api.Get("/healthz", healthH.Healthz)
		api.Get("/readyz", healthH.Readyz)

		// Real-Time WebSocket (autentikasi via query ?token=...)
		api.Get("/ws", chatH.HandleWS)

		// Public
		api.Get("/settings/public", catalogH.GetPublicSettings)
		api.Get("/banners", catalogH.ListBanners)
		api.Get("/categories", catalogH.ListCategories)
		api.Get("/products", catalogH.ListProducts)
		api.Get("/products/{slug}", catalogH.GetProductBySlug)
		api.Get("/products/{id}/reviews", catalogH.ListProductReviews)

		// Auth
		api.Route("/auth", func(auth chi.Router) {
			auth.Post("/register", authH.Register)
			auth.Post("/login", authH.Login)
			auth.Post("/refresh", authH.Refresh)
			auth.Post("/logout", authH.Logout)
		})

		// Protected user routes
		api.Group(func(priv chi.Router) {
			priv.Use(middleware.Auth(cfg.JWTAccessSecret, pool))

			priv.Get("/me", authH.Me)
			priv.Put("/me", accountH.UpdateMe)
			priv.Get("/me/addresses", accountH.ListAddresses)
			priv.Post("/me/addresses", accountH.CreateAddress)
			priv.Put("/me/addresses/{id}", accountH.UpdateAddress)
			priv.Delete("/me/addresses/{id}", accountH.DeleteAddress)

			priv.Get("/wishlist", accountH.ListWishlist)
			priv.Post("/wishlist/{productId}", accountH.AddWishlist)
			priv.Delete("/wishlist/{productId}", accountH.RemoveWishlist)

			priv.Route("/cart", func(c chi.Router) {
				c.Get("/", cartH.GetCart)
				c.Post("/items", cartH.AddCartItem)
				c.Put("/items/{id}", cartH.UpdateCartItem)
				c.Delete("/items/{id}", cartH.DeleteCartItem)
			})

			priv.Post("/checkout/preview", cartH.PreviewCheckout)
			priv.Post("/checkout", cartH.ExecuteCheckout)

			priv.Route("/orders", func(o chi.Router) {
				o.Get("/", orderH.ListOrders)
				o.Get("/{id}", orderH.GetOrderDetail)
				o.Get("/{id}/invoice", orderH.GetInvoice)
				o.Post("/{id}/cancel", orderH.CancelOrder)
				o.Post("/{id}/complete", orderH.CompleteOrder)
			})

			priv.Post("/reviews", orderH.CreateReview)

			priv.Route("/notifications", func(n chi.Router) {
				n.Get("/", orderH.ListNotifications)
				n.Patch("/{id}/read", orderH.MarkNotificationRead)
				n.Post("/read-all", orderH.MarkAllNotificationsRead)
			})

			priv.Route("/wallet", func(w chi.Router) {
				w.Get("/", walletH.GetSummary)
				w.Get("/transactions", walletH.ListTransactions)
				w.Post("/daily-claim", walletH.DailyClaim)
				w.Get("/topups", walletH.ListTopups)
				w.Post("/topups", walletH.CreateTopup)
				w.Post("/vouchers/redeem", walletH.RedeemVoucher)
			})

			// Seller Mandiri routes
			priv.Route("/seller", func(s chi.Router) {
				s.Post("/upload", handler.UploadImage)
				s.Post("/store", sellerH.CreateStore)
				s.Get("/store", sellerH.GetStore)
				s.Put("/store", sellerH.UpdateStore)

				s.Get("/products", sellerH.ListProducts)
				s.Post("/products", sellerH.CreateProduct)
				s.Put("/products/{id}", sellerH.UpdateProduct)
				s.Delete("/products/{id}", sellerH.ArchiveProduct)
				s.Post("/products/{id}/variants", sellerH.AddVariant)
				s.Put("/variants/{variantId}", sellerH.UpdateVariant)
				s.Put("/products/{id}/price-tiers", sellerH.ReplacePriceTiers)

				s.Get("/orders", sellerH.ListOrders)
				s.Post("/orders/{id}/confirm", sellerH.ConfirmOrder)
				s.Post("/orders/{id}/ship", sellerH.ShipOrder)
				s.Post("/orders/{id}/reject", sellerH.RejectOrder)

				// Real-Time Seller-to-Seller Chat
				s.Get("/chats", chatH.ListRooms)
				s.Post("/chats", chatH.CreateOrGetRoom)
				s.Get("/chats/{roomId}/messages", chatH.GetRoomMessages)
				s.Post("/chats/{roomId}/messages", chatH.SendMessage)
			})

			// Super Admin routes
			priv.Route("/admin", func(adm chi.Router) {
				adm.Use(middleware.RequireRole("super_admin"))

				adm.Get("/dashboard/stats", adminH.GetDashboardStats)

				adm.Get("/users", adminH.ListUsers)
				adm.Post("/users/{id}/suspend", adminH.SuspendUser)
				adm.Post("/users/{id}/activate", adminH.ActivateUser)
				adm.Post("/users/{id}/reset-password", adminH.ResetUserPassword)
				adm.Delete("/users/{id}", adminH.DeleteUser)

				adm.Get("/stores", adminH.ListStores)
				adm.Post("/stores/{id}/suspend", adminH.SuspendStore)
				adm.Post("/stores/{id}/activate", adminH.ActivateStore)

				adm.Get("/products", adminH.ListProducts)
				adm.Put("/products/{id}/moderate", adminH.ModerateProduct)

				adm.Post("/categories", adminH.CreateCategory)
				adm.Put("/categories/{id}", adminH.UpdateCategory)
				adm.Delete("/categories/{id}", adminH.DeleteCategory)

				adm.Get("/orders", adminH.ListOrders)
				adm.Put("/orders/{id}/status", adminH.UpdateOrderStatus)
				adm.Post("/orders/{id}/refund", adminH.RefundOrder)

				adm.Get("/topups", adminH.ListTopups)
				adm.Post("/topups/{id}/approve", adminH.ApproveTopup)
				adm.Post("/topups/{id}/reject", adminH.RejectTopup)

				adm.Post("/wallets/{userId}/adjust", adminH.AdjustWallet)
				adm.Get("/ledger", adminH.ListLedger)
				adm.Get("/ledger/reconcile", adminH.ReconcileLedger)

				adm.Get("/vouchers", adminH.ListVouchers)
				adm.Post("/vouchers", adminH.CreateVoucher)
				adm.Put("/vouchers/{id}", adminH.UpdateVoucher)
				adm.Delete("/vouchers/{id}", adminH.DeleteVoucher)

				adm.Get("/banners", adminH.ListBanners)
				adm.Post("/banners", adminH.CreateBanner)
				adm.Put("/banners/{id}", adminH.UpdateBanner)
				adm.Delete("/banners/{id}", adminH.DeleteBanner)

				adm.Get("/audit-logs", adminH.ListAuditLogs)
				adm.Get("/settings", adminH.GetSettings)
				adm.Put("/settings", adminH.UpdateSettings)
			})
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info().Str("port", cfg.APIPort).Msg("HaluMart API listening")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info().Msg("HaluMart API stopped gracefully")
}
