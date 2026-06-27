package controllers


import (

"net/http"

"fmt"

"github.com/gin-gonic/gin"

"goshop/data"

"goshop/models"

)


func ObtenerProductos(c *gin.Context){


c.JSON(
http.StatusOK,
data.Productos,
)


}



func CrearProducto(c *gin.Context){


var producto models.Producto



if err := c.ShouldBindJSON(&producto); err != nil {


c.JSON(
400,
gin.H{
"error":"Datos inválidos",
},
)


return

}



data.Productos =
append(data.Productos, producto)



c.JSON(
201,
gin.H{
"mensaje":"Producto creado",
"producto":producto,
},
)


}

func ObtenerProductoPorID(c *gin.Context){

	id := c.Param("id")


	for _, producto := range data.Productos {


		if fmt.Sprint(producto.ID) == id {


			c.JSON(
				200,
				producto,
			)


			return
		}

	}


	c.JSON(
	404,
	gin.H{
		"mensaje":"Producto no encontrado",
	},
)

}

func ActualizarProducto(c *gin.Context){

	id := c.Param("id")


	var datos models.Producto


	if err := c.ShouldBindJSON(&datos); err != nil {

		c.JSON(
			400,
			gin.H{
				"error":"Datos incorrectos",
			},
		)

		return
	}



	for i, producto := range data.Productos {


		if fmt.Sprint(producto.ID) == id {


			data.Productos[i].Nombre = datos.Nombre

			data.Productos[i].Precio = datos.Precio

			data.Productos[i].Stock = datos.Stock



			c.JSON(
				200,
				gin.H{
					"mensaje":"Producto actualizado",
					"producto":data.Productos[i],
				},
			)


			return

		}

	}



	c.JSON(
	404,
	gin.H{
		"mensaje":"Producto no encontrado",
	},
	)

}

func EliminarProducto(c *gin.Context) {

	id := c.Param("id")

	for i, producto := range data.Productos {

		if fmt.Sprint(producto.ID) == id {

			data.Productos = append(data.Productos[:i], data.Productos[i+1:]...)

			c.JSON(200, gin.H{
				"mensaje": "Producto eliminado",
			})

			return
		}
	}

	c.JSON(404, gin.H{
		"mensaje": "Producto no encontrado",
	})
}