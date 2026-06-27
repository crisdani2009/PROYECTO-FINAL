package controllers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"goshop/models"
)


var usuarios []models.Usuario
var siguienteID int = 1


func RegistrarUsuario(c *gin.Context){

	var usuario models.Usuario


	c.ShouldBindJSON(&usuario)


	usuario.ID = siguienteID
	siguienteID++


	usuarios = append(usuarios, usuario)


	c.JSON(http.StatusCreated, gin.H{

		"mensaje":"Usuario registrado correctamente",

		"usuario": gin.H{
			"id": usuario.ID,
			"nombre": usuario.Nombre,
			"correo": usuario.Correo,
		},
	})

}

func ObtenerUsuarios(c *gin.Context){

	c.JSON(200, usuarios)

}