package service

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/chromedp/chromedp"

	"scrafty/internal/data/responses"
)

// Lista de User Agents para rotar en las solicitudes y evitar bloqueos
var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/121.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 6.1; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Edge/20.10240.16384.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:124.0) Gecko/20100101 Firefox/124.0",
}

// splitIntoParts divide un slice en N partes aproximadamente iguales
func splitIntoParts(data []string, parts int) [][]string {
	if len(data) == 0 || parts <= 0 {
		return nil
	}
	if len(data) < parts {
		parts = len(data)
	}

	chunkSize := (len(data) + parts - 1) / parts
	var result [][]string
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		result = append(result, data[i:end])
	}
	return result
}

// scrapeUser visita la URL de livesubs.io y extrae la cantidad de seguidores
func scrapeUser(ctx context.Context, url string, userAgent string) (string, string, error) {
	var followers, follows string

	tasks := chromedp.Tasks{
		chromedp.Navigate(url),                                           // Navega a la URL del usuario
		chromedp.Sleep(15 * time.Second),                                 // Espera para que cargue completamente
		chromedp.WaitVisible(`.odometer-digit-spacer`, chromedp.ByQuery), // Espera a que el selector esté visible
		chromedp.Text(`.odometer-value`, &followers, chromedp.ByQuery),   // Extrae el texto de seguidores
	}
	err := chromedp.Run(ctx, tasks)
	if err != nil {
		return "", "", err
	}
	return followers, follows, nil
}

// ScrapService realiza el scraping para un slice de usuarios y genera CSV y resultados de Benford
func ScrapService(users []string) responses.Response {

	// Inicializar CSV con cabecera
	data := [][]string{
		{"Usuario", "Seguidores"},
	}

	// Contador de primer dígito para la ley de Benford
	count := []int{0, 0, 0, 0, 0, 0, 0, 0, 0}

	// Dividir usuarios en grupos según cantidad de User Agents
	userGroups := splitIntoParts(users, len(userAgents))
	var wg sync.WaitGroup

	// Ruta de Edge
	edgePath := `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`

	fmt.Println("Iniciando scraping con Edge...")

	// Lanzar scraping concurrente por cada grupo de usuarios
	for i, group := range userGroups {
		wg.Add(1)
		go func(group []string, userAgent string, instance int) {
			defer wg.Done()

			// Configuración de Chrome/Edge para cada goroutine
			allocatorCtx, cancelAllocator := chromedp.NewExecAllocator(
				context.Background(),
				append(chromedp.DefaultExecAllocatorOptions[:],
					chromedp.ExecPath(edgePath),
					chromedp.Flag("headless", true), // Ejecutar en modo headless
					chromedp.UserAgent(userAgent),   // Rotar User Agent
					chromedp.Flag("disable-gpu", true),
					chromedp.Flag("no-sandbox", true),
				)...,
			)
			defer cancelAllocator()

			ctx, cancel := chromedp.NewContext(allocatorCtx)
			defer cancel()

			// Scraping de cada usuario del grupo
			for _, user := range group {
				url := fmt.Sprintf("https://livesubs.io/en/instagram?id=%s", user)
				fmt.Printf("[Instancia %d] Visitando: %s\n", instance, url)

				followers, _, err := scrapeUser(ctx, url, userAgent)
				if err != nil {
					log.Printf("[Instancia %d] Error en %s: %v\n", instance, user, err)
					continue
				}

				// Guardar resultado en CSV
				data = append(data, []string{user, followers})

				// Contar primer dígito para la ley de Benford
				digit, _ := strconv.Atoi(followers)
				if digit > 0 {
					count[digit-1] = count[digit-1] + 1
				}

			}
		}(group, userAgents[i%len(userAgents)], i+1)

	}

	wg.Wait() // Esperar a que todas las goroutines terminen
	fmt.Println("Scraping completado")

	// Crear archivo CSV
	file, err := os.Create("usuarios.csv")
	if err != nil {
		log.Fatalf("Error creando archivo: %v", err)
	}
	defer file.Close()

	// Crear escritor CSV con separador ';'
	writer := csv.NewWriter(file)
	writer.Comma = ';'
	defer writer.Flush()

	for _, row := range data {
		if err := writer.Write(row); err != nil {
			log.Fatalf("Error escribiendo fila: %v", err)
		}
	}

	log.Println("Archivo CSV creado correctamente ✅")

	// Retornar estructura de respuesta con Benford hardcodeado y valores reales contados
	fmt.Println(count)
	total := 0

	for _, n := range count {
		total += n
	}
	// Calcular Benford esperado
	benford := make([]int, 9)
	for d := 1; d <= 9; d++ {
		prob := math.Log10(1 + 1/float64(d))                  // P(d)
		benford[d-1] = int(math.Round(prob * float64(total))) // convertir a entero
	}
	res := responses.Response{
		Reales: count, Benford: benford,
	}

	return res
}
