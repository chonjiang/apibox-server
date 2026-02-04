package v1

import (
	"fmt"
	"net/http"

	"apibox_server/models"

	"github.com/gin-gonic/gin"
)

// GetUsers 获取用户列表
func GetUsers(c *gin.Context) {
	users := []models.User{
		{ID: 1, Name: "张三", Email: "zhangsan@example.com"},
		{ID: 2, Name: "李四", Email: "lisi@example.com"},
		{ID: 3, Name: "王五", Email: "wangwu@example.com"},
	}

	response := models.SuccessResponse("获取用户列表成功", map[string]interface{}{
		"users": users,
		"total": len(users),
	})
	c.JSON(http.StatusOK, response)
}

// GetUserByID 根据 ID 获取用户
func GetUserByID(c *gin.Context) {
	id := c.Param("id")
	response := models.SuccessResponse(
		fmt.Sprintf("获取用户 %s 成功", id),
		map[string]interface{}{
			"id":    id,
			"name":  "用户" + id,
			"email": fmt.Sprintf("user%s@example.com", id),
		},
	)
	c.JSON(http.StatusOK, response)
}

// CreateUser 创建用户
func CreateUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response := models.ErrorResponse(http.StatusBadRequest, "请求参数错误", err)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	response := models.SuccessResponse("创建用户成功", map[string]interface{}{
		"id":     999,
		"name":   req.Name,
		"email":  req.Email,
		"status": "created",
	})
	c.JSON(http.StatusCreated, response)
}

// UpdateUser 更新用户
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response := models.ErrorResponse(http.StatusBadRequest, "请求参数错误", err)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	response := models.SuccessResponse(
		fmt.Sprintf("更新用户 %s 成功", id),
		map[string]interface{}{
			"id":     id,
			"name":   req.Name,
			"email":  req.Email,
			"status": "updated",
		},
	)
	c.JSON(http.StatusOK, response)
}

// DeleteUser 删除用户
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	response := models.SuccessResponse(
		fmt.Sprintf("删除用户 %s 成功", id),
		map[string]interface{}{
			"id":     id,
			"status": "deleted",
		},
	)
	c.JSON(http.StatusOK, response)
}
