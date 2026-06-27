package data

import "goshop/models"

var Productos = []models.Producto{
	{
		ID:      1,
		Nombre:  "Laptop ASUS",
		Precio:  900,
		Stock:   10,
	},
	{
		ID:      2,
		Nombre:  "Mouse Gamer",
		Precio:  35,
		Stock:   50,
	},
}

var Usuarios = []models.Usuario{}