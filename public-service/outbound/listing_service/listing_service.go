package listingservice

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"public-service/config"
)

type IListingService interface {
	GetListingByFilter(userID int) (*ListingServiceGetListingByFilterResponse, error)
	CreateListing(userID, listingType, price string) (*ListingServiceCreateListingResponse, error)
}

type ListingServiceOutbound struct {
	baseURL string
}

func NewListingServiceOutbound(cfg *config.Config) *ListingServiceOutbound {
	return &ListingServiceOutbound{
		baseURL: cfg.ListingServiceURL,
	}
}

func (uc *ListingServiceOutbound) GetListingByFilter(userID, pageNum, pageSize string) (*ListingServiceGetListingByFilterResponse, error) {
	var result ListingServiceGetListingByFilterResponse
	listingURL := fmt.Sprintf("%s/listings?page_num=%s&page_size=%s", uc.baseURL, pageNum, pageSize)
	if userID != "" {
		listingURL += "&user_id=" + userID
	}

	resp, err := http.Get(listingURL)
	if err != nil {
		fmt.Println("resp error:", err)
		return &ListingServiceGetListingByFilterResponse{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	return &result, nil
}

func (uc *ListingServiceOutbound) CreateListing(userID, listingType, price string) (*ListingServiceCreateListingResponse, error) {
	var result ListingServiceCreateListingResponse

	listingURL := fmt.Sprintf("%s/listings", uc.baseURL)
	resp, err := http.PostForm(listingURL, map[string][]string{
		"user_id":      {userID},
		"listing_type": {listingType},
		"price":        {price},
	})
	if err != nil {
		return &ListingServiceCreateListingResponse{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	return &result, nil
}
