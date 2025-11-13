package router

import (
	"scrafty/config/cors"         // Importa la configuración de CORS personalizada
	"scrafty/internal/controller" // Importa los controladores donde están las funciones que manejan la lógica

	"github.com/gin-gonic/gin" // Importa el framework Gin para crear la API
)

// SetupRouter configura y devuelve el router de la API
func SetupRouter() *gin.Engine {
	// Crea una instancia del router con la configuración por defecto de Gin
	router := gin.Default()

	// Aplica middleware de CORS usando la configuración personalizada
	router.Use(cors.GetCORSConfig())

	// Ruta de prueba GET /ping
	// Sirve para verificar que el servidor está funcionando
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong", // Devuelve un JSON simple con mensaje "pong"
		})
	})

	// Ruta POST /benford
	// Llama al controlador PostScrap para procesar los datos enviados en la petición
	router.POST("/benford", controller.PostScrap)

	// Devuelve el router configurado para que el servidor lo use
	return router
}
