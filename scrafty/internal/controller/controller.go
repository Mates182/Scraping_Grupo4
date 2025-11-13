package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"scrafty/internal/service"
	"time"

	"net/http"

	"scrafty/internal/data/models"
	"scrafty/internal/data/requests"

	"github.com/gin-gonic/gin"
)

// PostScrap maneja la petición POST a /benford
func PostScrap(c *gin.Context) {
	start := time.Now() // ⏱️ Marca el inicio de la ejecución para medir tiempo

	// BindJSON convierte el body de la petición en el struct Request
	var req requests.Request
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convertimos el struct a JSON para enviarlo a otro servicio
	jsonData, err := json.Marshal(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error preparando request"})
		return
	}

	// Hacemos POST al servicio de followers en localhost:8000
	resp, err := http.Post("http://localhost:8000/followers", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Error al comunicarse con el servicio followers"})
		return
	}
	defer resp.Body.Close() // Cerramos la respuesta al finalizar

	// Leer el contenido de la respuesta
	body, _ := io.ReadAll(resp.Body)

	// Imprime el contenido bruto para depuración
	fmt.Println("Contenido bruto de la respuesta:", string(body))

	// Convertimos el JSON recibido en un slice de objetos User
	var usersObjs []models.User
	if err := json.Unmarshal(body, &usersObjs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error parseando respuesta"})
		return
	}

	// Extraemos solo los nombres de usuario a un slice de strings
	users := make([]string, 0, len(usersObjs))
	for _, u := range usersObjs {
		users = append(users, u.Username)
	}

	// Guardamos los usuarios en un struct `result` para enviar al servicio
	var result struct {
		Users []string `json:"users"`
	}
	result.Users = users

	// Imprime los usuarios obtenidos
	fmt.Println("Usuarios obtenidos:", result.Users)

	// Llama al servicio ScrapService para procesar los usuarios
	res := service.ScrapService(result.Users)

	// Calcula el tiempo que tomó ejecutar toda la función
	elapsed := time.Since(start)
	fmt.Printf("Tiempo de ejecución: %s\n", elapsed)

	// Devuelve la respuesta al cliente en formato JSON con indentación
	c.IndentedJSON(http.StatusCreated, res)
}
