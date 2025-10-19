package main

import (
	"log"
	"public-service/config"
	"public-service/handler"
	listingservice "public-service/outbound/listing_service"
	userservice "public-service/outbound/user_service"

	"github.com/gin-gonic/gin"
)

// -------------------- MAIN --------------------
func main() {
	cfg := config.LoadConfig()
	userOutbound := userservice.NewUserServiceOutbound(cfg)
	listingOutbound := listingservice.NewListingServiceOutbound(cfg)

	gin.SetMode(gin.DebugMode)
	r := gin.Default()
	api := r.Group("/public-api")
	{
		api.GET("/listings", handler.GetPublicListings(cfg, userOutbound, listingOutbound))
		api.POST("/users", handler.CreatePublicUser(cfg, userOutbound))
		api.POST("/listings", handler.CreatePublicListing(cfg, userOutbound, listingOutbound))
	}

	log.Printf("🚀 Public API running on http://localhost:%s \n", cfg.Port)
	r.Run(":" + cfg.Port)
}
