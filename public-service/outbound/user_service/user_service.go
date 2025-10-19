package userservice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"public-service/config"
	"strconv"
	"strings"
)

type IUserService interface {
	GetUserByFilter(userID int) (UserServiceGetUserByFilterResponse, error)
	CreateUser(name string) (UserServiceCreateUserResponse, error)
	GetUserByID(userID int) (UserServiceGetUserByIDResponse, error)
}

type UserServiceOutbound struct {
	baseURL string
}

func NewUserServiceOutbound(cfg *config.Config) *UserServiceOutbound {
	return &UserServiceOutbound{
		baseURL: cfg.UserServiceURL,
	}
}

func (uc *UserServiceOutbound) GetUserByFilter(userIDs []int) (UserServiceGetUserByFilterResponse, error) {
	var result UserServiceGetUserByFilterResponse

	strNums := make([]string, len(userIDs))
	for i, n := range userIDs {
		strNums[i] = strconv.Itoa(n)
	}
	param := strings.Join(strNums, ",")

	url := fmt.Sprintf("%s/users/filter?ids=%v", uc.baseURL, param)
	fmt.Println(url)
	resp, err := http.Get(url)
	if err != nil {
		return UserServiceGetUserByFilterResponse{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	fmt.Println("GetUserByFilter response:", string(body))
	return result, nil
}

func (uc *UserServiceOutbound) CreateUser(name string) (UserServiceCreateUserResponse, error) {
	var result UserServiceCreateUserResponse

	url := uc.baseURL + "/users"
	form := fmt.Sprintf("name=%s", name)

	fmt.Println("url:", url)

	resp, err := http.Post(url, "application/x-www-form-urlencoded", bytes.NewBufferString(form))
	if err != nil {
		return UserServiceCreateUserResponse{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	return result, nil
}

func (uc *UserServiceOutbound) GetUserByID(userID int) (UserServiceGetUserByIDResponse, error) {
	var result UserServiceGetUserByIDResponse

	url := fmt.Sprintf("%s/users/%d", uc.baseURL, userID)
	resp, err := http.Get(url)
	if err != nil {
		return UserServiceGetUserByIDResponse{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	return result, nil
}
