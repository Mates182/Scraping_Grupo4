package cors

import (
	"github.com/gin-contrib/cors" // Paquete para manejar CORS en Gin
	"github.com/gin-gonic/gin"
)

// GetCORSConfig retorna un middleware de Gin configurado para CORS
func GetCORSConfig() gin.HandlerFunc {
	// Configuración de CORS
	corsConfig := cors.New(cors.Config{
		AllowAllOrigins: true, // Permite solicitudes desde cualquier origen
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS",
		}, // Métodos HTTP permitidos
		AllowHeaders: []string{
			"Origin", "Content-Length", "Content-Type", "Authorization",
		}, // Encabezados permitidos
		AllowCredentials: true, // Permite enviar cookies o credenciales
	})

	// Retorna el middleware listo para usar con router.Use()
	return corsConfig
}
