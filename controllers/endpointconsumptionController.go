package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	mydata "templates/controllers/data"

	"github.com/gofiber/fiber/v2"
)

func CatalogItem(c *fiber.Ctx) (mydata.Catalogs, error) {
	templateID := c.Params("id")
	fmt.Println("=============================\n", templateID)
	requestBody := map[string]interface{}{
		"config": map[string]interface{}{
			"populate_data": false,
			"page":          1,
			"rows":          15,
			"sort_field":    []interface{}{},
		},
		"filter": map[string]interface{}{
			"product_id": map[string]interface{}{
				"match_mode": "lte",
				"value":      "232",
			},
			"account_id": map[string]interface{}{
				"match_mode": "in",
				"value":      "",
			},
			"sku": map[string]interface{}{
				"match_mode": "contains",
				"value":      "BERLIN-5",
			},
		},
	}

	// Serializa el cuerpo a JSON
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		log.Fatalf("Error al serializar el cuerpo: %v", err)
	}

	// Configura la petición HTTP
	url := "https://edge01.shipedge.com/edge/catalog/list"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Fatalf("Error al crear la petición HTTP: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", "access_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHBfdHlwZSI6MSwicmwiOiJTVVBFUl9BRE1JTiIsImV4cCI6MTc1MTM4MjU2MywianRpIjoiNjcifQ.ZGsXiWkEaIgpJn9j-m1BG1kdz_UzG-Y1ZZiB9uSjjwk")

	// Realiza la petición HTTP
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error al realizar la petición: %v", err)
	}
	defer resp.Body.Close()

	// Lee la respuesta
	var responseData struct { // Declare responseData with the appropriate structure
		Data     []mydata.Catalogs `json:"data"`
		Accounts interface{}       `json:"accounts"`
		Page     int               `json:"page"`
		Total    int               `json:"total"`
		Rows     int               `json:"rows"`
	}
	body, err := ioutil.ReadAll(resp.Body) // Read the body into a byte slice
	if err != nil {
		log.Fatalf("Error al leer la respuesta: %v", err)
	}
	defer resp.Body.Close() // Ensure the body is closed after reading

	err = json.Unmarshal(body, &responseData) // Unmarshal the body into responseData
	if err != nil {
		log.Fatalf("Error al deserializar la respuesta: %v", err)
	}

	fmt.Println(responseData)

	// var responseData map[string][]mydata.CatalogResponse
	// // var responseData map[string]interface{}
	// err = json.Unmarshal(body, &responseData) // Unmarshal the body into responseData
	// if err != nil {
	// 	return nil, fmt.Errorf("error al deserializar la respuesta: %v", err)
	// }
	// Decodifica la respuesta JSON

	return responseData.Data[0], nil // Return the data field from the response

}
