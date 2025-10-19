package handler

import (
	"net/http"
	"service-user/domain"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Create User
func CreateUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.PostForm("name")
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"result": false, "error": "name is required"})
			return
		}

		now := time.Now().UnixMicro()
		user := domain.UserEntity{
			Name:      name,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"result": false, "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"result": true, "user": user})
	}
}

// Get all users with pagination
func GetAllUsers(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		pageNumStr := c.DefaultQuery("page_num", "1")
		pageSizeStr := c.DefaultQuery("page_size", "10")
		userID := c.Query("user_id")

		pageNum, _ := strconv.Atoi(pageNumStr)
		pageSize, _ := strconv.Atoi(pageSizeStr)
		if pageNum < 1 {
			pageNum = 1
		}
		if pageSize < 1 {
			pageSize = 10
		}

		var err error
		var users []domain.UserEntity
		offset := (pageNum - 1) * pageSize
		if userID != "" {
			err = db.Order("created_at DESC").Offset(offset).Limit(pageSize).Where("user_id = ?", userID).Find(&users).Error
		} else {
			err = db.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users).Error
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"result": false, "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"result": true, "users": users})
	}
}

// Get user by ID
func GetUserByID(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var user domain.UserEntity
		if err := db.First(&user, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"result": false, "error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"result": true, "user": user})
	}
}

func GetUserByFilterIds(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ids := c.Query("ids")
		sliceIDs := strings.Split(ids, ",")

		var users []domain.UserEntity
		if err := db.Where("id in (?)", sliceIDs).Find(&users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"result": false, "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"result": true, "user": users})
	}
}
