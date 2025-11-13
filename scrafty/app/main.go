package main

import (
	"scrafty/router" // Importa el paquete router donde se configura todas las rutas y middleware
)

func main() {
	// Configura el router con todas las rutas y middleware
	router := router.SetupRouter()

	// Inicia el servidor en localhost puerto 8080
	router.Run("localhost:8080")
}
