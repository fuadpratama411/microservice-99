package userservice

type UserResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type UserServiceGetUserByFilterResponse struct {
	Result bool           `json:"result"`
	User   []UserResponse `json:"user"`
}

type UserServiceCreateUserResponse struct {
	Result bool         `json:"result"`
	User   UserResponse `json:"user"`
}

type UserServiceGetUserByIDResponse struct {
	Result bool         `json:"result"`
	User   UserResponse `json:"user"`
}
