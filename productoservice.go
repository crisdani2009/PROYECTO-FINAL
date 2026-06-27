package services

import (
	"fmt"
	"goshop/data"
	"goshop/models"
)

func AgregarProducto(
	id int,
	nombre string,
	precio float64,
	stock int,
) {

	nuevo := models.Producto{
		ID: id,
		Nombre: nombre,
		Precio: precio,
		Stock: stock,
	}

	data.Productos = append(
		data.Productos,
		nuevo,
	)

	fmt.Println("Producto agregado")
}

func MostrarProductos() {

	for _, producto := range data.Productos {

		fmt.Println("ID:", producto.ID)
		fmt.Println("Nombre:", producto.Nombre)
		fmt.Println("Precio:", producto.Precio)
		fmt.Println("Stock:", producto.Stock)

		fmt.Println("-------------")
	}
}