package v1handler

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"github.com/user-manager-gin-framework/utils"
)

type UserHandler struct {
}
type UserType struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Age      uint8  `json:"age" binding:"gt=0,lt=100"`
	Password string `json:"password" binding:"required"`
	Status   uint8  `json:"status" binding:"oneof=1 2"`
	Level    uint8  `json:"level" binding:"oneof=1 2"`
}
type UserResType struct {
	Uuid     string `json:"uuid" binding:"uuid"`
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Age      uint8  `json:"age" binding:"gt=0,lt=100"`
	Password string `json:"password" binding:"required"`
	Status   uint8  `json:"status" binding:"oneof=1 2"`
	Level    uint8  `json:"level" binding:"oneof=1 2"`
}
type UuidUserType struct {
	Uuid string `uri:"uuid" json:"uuid" binding:"uuid"`
}

var ListUser = []UserResType{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// Lấy danh sách user
func (u *UserHandler) GetUsers(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Lấy danh sách user thành công",
		"data":    ListUser,
	})
}

// Thêm user thành công
func (u *UserHandler) NewUser(c *gin.Context) {
	// Validation dữ liệu đầu vào
	var params UserType
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.Validator(err))
		return
	}
	for _, v := range ListUser {
		if v.Email == params.Email {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Email của người dùng này đã tồn tại"})
			return
		}

	}
	var userRes UserResType
	copier.Copy(&userRes, &params)
	userRes.Uuid = uuid.New().String()
	ListUser = append(ListUser, userRes)
	c.JSON(http.StatusOK, gin.H{"message": "Thêm người dùng mới thành công", "data": userRes})
}

// Lấy danh sách user theo uuid
func (u *UserHandler) GetUser(c *gin.Context) {
	var params UuidUserType
	if err := c.ShouldBindUri(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.Validator(err))
		return
	}
	for _, v := range ListUser {
		if v.Uuid == params.Uuid {
			c.JSON(http.StatusOK, gin.H{"message": "Lấy danh sách người dùng thành công", "data": v})
			return
		}
	}
	c.JSON(http.StatusBadRequest, gin.H{"message": "Người dùng không tồn tại để lấy thông tin"})
}

// Xóa người dùng theo Uuid
func (u *UserHandler) DeleteUser(c *gin.Context) {
	var params UuidUserType
	if err := c.ShouldBindUri(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.Validator(err))
		return
	}
	for k, v := range ListUser {
		if v.Uuid == params.Uuid {
			ListUser = slices.Delete(ListUser, k, k+1)
			c.Status(http.StatusNoContent)
			return
		}
	}
	c.JSON(http.StatusBadRequest, gin.H{"message": "Người dùng không tồn tại để xóa"})
}

// Cập nhật người dùng theo UUID
func (u *UserHandler) UpdateUser(c *gin.Context) {
	// Validation dữ liệu đầu vào
	var params UserType
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.Validator(err))
		return
	}
	for _, v := range ListUser {
		if v.Email == params.Email {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Email của người dùng này đã tồn tại"})
			return
		}

	}
	var userRes UserResType
	userRes.Uuid = uuid.New().String()
	ListUser = append(ListUser, userRes)
	c.JSON(http.StatusOK, gin.H{"message": "Cập nhật người dùng mới thành công", "data": userRes})
}
