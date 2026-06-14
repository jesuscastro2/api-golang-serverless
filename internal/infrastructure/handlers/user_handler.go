package handlers

import (
	"api-golang/internal/application"
	"api-golang/internal/domain"
	"api-golang/internal/infrastructure/auth"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	Service *application.UserService
}

func (h *UserHandler) Register(c *gin.Context) {

	var user domain.User

	if err := c.ShouldBindJSON(&user); err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	err := h.Service.Register(&user)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusCreated,
		gin.H{
			"message": "Usuario registrado",
		},
	)
}

func (h *UserHandler) Login(c *gin.Context) {

	var loginData domain.User

	c.ShouldBindJSON(&loginData)

	user, err := h.Service.Repo.GetByEmail(
		loginData.Email,
	)

	if err != nil {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"error": "Usuario no encontrado",
			},
		)

		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(loginData.Password),
	)

	if err != nil {

		c.JSON(
			http.StatusUnauthorized,
			gin.H{
				"error": "Contraseña incorrecta",
			},
		)

		return
	}

	token, _ := auth.GenerateToken(
		user.Email,
	)

	c.JSON(
		http.StatusOK,
		gin.H{
			"token": token,
		},
	)
}

func (h *UserHandler) GetUsers(c *gin.Context) {

	users, err := h.Service.GetUsers()

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		users,
	)
}

func (h *UserHandler) GetUser(c *gin.Context) {

	id, _ := strconv.Atoi(
		c.Param("id"),
	)

	user, err := h.Service.GetUserByID(id)

	if err != nil {

		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": "Usuario no encontrado",
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		user,
	)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {

	id, _ := strconv.Atoi(
		c.Param("id"),
	)

	var user domain.User

	c.ShouldBindJSON(&user)

	user.ID = id

	err := h.Service.UpdateUser(&user)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "Usuario actualizado",
		},
	)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {

	id, _ := strconv.Atoi(
		c.Param("id"),
	)

	err := h.Service.DeleteUser(id)

	if err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "Usuario eliminado",
		},
	)
}
