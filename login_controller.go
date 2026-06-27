package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"goshop/data"
	"goshop/models"
)

func Login(c *gin.Context) {

	var login models.Login

	if err := c.ShouldBindJSON(&login); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Datos incorrectos",
		})
		return
	}

	for _, usuario := range data.Usuarios {

		if usuario.Correo == login.Correo &&
			usuario.Password == login.Password {

			c.JSON(http.StatusOK, gin.H{
				"mensaje": "Inicio de sesión exitoso",
			})

			return
		}
	}

	c.JSON(http.StatusUnauthorized, gin.H{
		"error": "Correo o contraseña incorrectos",
	})
}