package handler

import (
	"belajar-clean-arsitektur/internal/domain"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	usecase domain.UserUseCase
}

func NewUserHandler(u domain.UserUseCase) *UserHandler {
	return &UserHandler{
		usecase: u,
	}
}
func (h *UserHandler) Create(c *gin.Context) {
	var user domain.User

	//binding JSON
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Wrong Data Format"})
		return
	}
	// pakai usecase
	err := h.usecase.Register(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// kembalikan respon standart
	c.JSON(http.StatusCreated, user)
}
func (h *UserHandler) GetByID(c *gin.Context) {
	// konversi id ke int
	id, _ := strconv.Atoi(c.Param("id"))

	// ambil data user
	user, err := h.usecase.GetProfile(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
		return
	}
	// kembalian data user
	c.JSON(http.StatusOK, user)

}
func (h *UserHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var user domain.User
	//binding JSON
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	// pakai usecase
	err := h.usecase.UpdateUser(id, &user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Update successfully"})

}
func (h *UserHandler) Delete(c *gin.Context) {
	// konversi id ke int
	id, _ := strconv.Atoi(c.Param("id"))

	// hapus user
	err := h.usecase.RemoveUser(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User Not Found"})
		return
	}
	// kembalian informasi
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("ID %v Removed Succesfully", id),
	})
}
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.usecase.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// kirim array kosong jika kosong
	if users == nil {
		users = []domain.User{}
	}
	c.JSON(http.StatusOK, users)
}
func (h *UserHandler) Purge(c *gin.Context) {
	if err := h.usecase.TruncateUser(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "All Users Deleted Succesfully"})
}
