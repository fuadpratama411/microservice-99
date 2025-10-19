package handler

import (
	"fmt"
	"net/http"
	"public-service/config"
	publicdomain "public-service/domain"
	listingservice "public-service/outbound/listing_service"
	userservice "public-service/outbound/user_service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// -------------------- Handlers --------------------
func GetPublicListings(
	cfg *config.Config,
	userOt *userservice.UserServiceOutbound,
	listingOt *listingservice.ListingServiceOutbound,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		pageNum := c.DefaultQuery("page_num", "1")
		pageSize := c.DefaultQuery("page_size", "10")
		userID := c.Query("user_id")

		listingResp, err := listingOt.GetListingByFilter(userID, pageNum, pageSize)
		if err != nil || !listingResp.Result {
			c.JSON(http.StatusInternalServerError, gin.H{"result": false, "error": "failed to fetch listings"})
			return
		}

		if len(listingResp.Listings) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"result":   true,
				"listings": []publicdomain.Listing{},
			})
			return
		}

		var listOfUserID []int
		for _, listing := range listingResp.Listings {
			listOfUserID = append(listOfUserID, listing.UserID)
		}

		userResp, err := userOt.GetUserByFilter(listOfUserID)
		if err != nil || !userResp.Result {
			c.JSON(http.StatusInternalServerError, gin.H{"result": false, "error": "failed to fetch users"})
			return
		}

		fmt.Println("userResp", userResp.User)

		var userMap = make(map[int]userservice.UserResponse)
		for _, user := range userResp.User {
			userMap[user.ID] = user
		}

		var listringResult publicdomain.GetListingResponse
		for _, listing := range listingResp.Listings {
			listringResult.Listings = append(listringResult.Listings, publicdomain.Listing{
				ID:          listing.ID,
				ListingType: listing.ListingType,
				Price:       listing.Price,
				CreatedAt:   listing.CreatedAt,
				UpdatedAt:   listing.UpdatedAt,
				User: &publicdomain.User{
					ID:        userMap[listing.UserID].ID,
					Name:      userMap[listing.UserID].Name,
					CreatedAt: userMap[listing.UserID].CreatedAt,
					UpdatedAt: userMap[listing.UserID].UpdatedAt,
				},
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"result":   true,
			"listings": listringResult.Listings,
		})
	}
}

func CreatePublicUser(
	cfg *config.Config,
	userOt *userservice.UserServiceOutbound,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Name string `json:"name"`
		}
		if err := c.BindJSON(&req); err != nil || req.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}

		userResp, err := userOt.CreateUser(req.Name)
		if err != nil || !userResp.Result {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"user": userResp.User})
	}
}

func CreatePublicListing(
	cfg *config.Config,
	userOt *userservice.UserServiceOutbound,
	listingOt *listingservice.ListingServiceOutbound,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			UserID      int    `json:"user_id"`
			ListingType string `json:"listing_type"`
			Price       int    `json:"price"`
		}
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
			return
		}

		if req.UserID <= 0 || req.Price <= 0 || (req.ListingType != "rent" && req.ListingType != "sale") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid fields"})
			return
		}

		// validati user exists
		userResp, err := userOt.GetUserByID(req.UserID)
		if err != nil || !userResp.Result || userResp.User.ID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user does not exist"})
			return
		}

		listingResp, err := listingOt.CreateListing(strconv.Itoa(req.UserID), req.ListingType, strconv.Itoa(req.Price))
		if err != nil || !listingResp.Result {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create listing"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"listing": listingResp.Listing})
	}
}
