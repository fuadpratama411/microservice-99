package domain

type User struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type Listing struct {
	ID          int    `json:"id"`
	ListingType string `json:"listing_type"`
	Price       int    `json:"price"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
	User        *User  `json:"user,omitempty"`
}
type GetListingResponse struct {
	Result   bool      `json:"result"`
	Listings []Listing `json:"listings"`
}

type UserServiceResponse struct {
	Result bool   `json:"result"`
	Users  []User `json:"users"`
	User   *User  `json:"user"`
}
