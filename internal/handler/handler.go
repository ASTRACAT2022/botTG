package handler

import (
	"remnawave-tg-shop-bot/internal/cache"
	"remnawave-tg-shop-bot/internal/database"
	"remnawave-tg-shop-bot/internal/payment"
	"remnawave-tg-shop-bot/internal/sync"
	"remnawave-tg-shop-bot/internal/translation"
)

type Handler struct {
	customerRepository  *database.CustomerRepository
	purchaseRepository  *database.PurchaseRepository
	translation         *translation.Manager
	subscriptionService *payment.SubscriptionService
	syncService         *sync.SyncService
	cache               *cache.Cache
}

func NewHandler(
	syncService *sync.SyncService,
	subscriptionService *payment.SubscriptionService,
	translation *translation.Manager,
	customerRepository *database.CustomerRepository,
	purchaseRepository *database.PurchaseRepository,
	cache *cache.Cache) *Handler {
	return &Handler{
		syncService:         syncService,
		subscriptionService: subscriptionService,
		customerRepository:  customerRepository,
		purchaseRepository:  purchaseRepository,
		translation:         translation,
		cache:               cache,
	}
}
