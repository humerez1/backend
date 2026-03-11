package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"templates/database"

	"gopkg.in/yaml.v3"
)

func Yml() {
	filePath := "docs/oas.yml"
	ynlFile, err := os.ReadFile(filePath)
	database.Connect()
	db := database.DB
	if err != nil {
		fmt.Println("Error al leer el archivo:", err)
		return
	}
	// fmt.Println(string(ynlFile))

	var oasDoc map[string]interface{}
	err = yaml.Unmarshal(ynlFile, &oasDoc)
	if err != nil {
		fmt.Println("Error al analizar el archivo YAML:", err)
		return
	}
	var count int
	data := db.Raw("SELECT COUNT(*) AS count FROM templates").Scan(&count)
	if data.Error != nil {
		log.Fatal(data.Error)
	}
	if count == 0 {
		fmt.Println("No hay registros en templates")
		return
	} else {
		var names string
		data := db.Raw("SELECT string_agg(name, ',') AS names FROM templates").Scan(&names)
		if data.Error != nil {
			log.Fatal(data.Error)
		}
		type ApiExamples struct {
			Name string
			Api  string
		}
		var apiExamples []ApiExamples
		data = db.Raw("SELECT name, api FROM templates").Scan(&apiExamples)
		if data.Error != nil {
			log.Fatal(data.Error)
		}
		fmt.Println(apiExamples)
		// fmt.Println(oasDoc)
		oasDoc["paths"].(map[string]interface{})["/api/v1/getPdf"].(map[string]interface{})["post"].(map[string]interface{})["description"] = "Generates a PDF file based on a template and input data. The template is retrieved by name, and the data is used to populate the template dynamically."
		/*oasDoc["paths"].(map[string]interface{})["/api/v1/getPdf"].(map[string]interface{})["post"].(map[string]interface{})["parameters"] = []interface{}{
			map[string]interface{}{
				"name":        "Name of templates",
				"in":          "query",
				"description": "Language of the PDF",
				"required":    false,
				"schema": map[string]interface{}{
					"type":    "string",
					"enum":    strings.Split(names, ","),
					"example": strings.Split(names, ",")[0],
				},
			},
		}*/
		// Crear un mapa para almacenar los ejemplos
		examplesMap := make(map[string]interface{})

		// Recorrer la lista de apiExamples y agregar cada ejemplo al mapa
		for _, example := range apiExamples {
			var data map[string]interface{}
			var exampleMap map[string]interface{}
			if strings.TrimSpace(example.Api) == "" {
				exampleMap = map[string]interface{}{
					"summary": fmt.Sprintf("Example for %s", example.Name),
					"value": map[string]interface{}{
						"name": example.Name,
						"data": map[string]interface{}{},
					},
				}
			}
			if strings.HasPrefix(strings.TrimSpace(example.Api), "{") {
				err := json.Unmarshal([]byte(example.Api), &data)
				if err != nil {
					log.Fatal(err)
				}
				yamlData := make(map[string]interface{})
				for k, item := range data {
					fmt.Println("Item:", item, k)
					/*if key, ok := item.(map[string]interface{}); ok {
					for k, v := range key {*/
					yamlData[k] = item
					/*}
					}*/
				}
				fmt.Println("Llegue aqui")
				fmt.Println(data)
				exampleMap = map[string]interface{}{
					"summary": fmt.Sprintf("Example for %s", example.Name),
					"value": map[string]interface{}{
						"name": example.Name,
						"data": []interface{}{yamlData},
					},
				}
			}
			examplesMap[example.Name] = exampleMap
		}

		// Actualizar el contenido de "examples" en el requestBody
		oasDoc["paths"].(map[string]interface{})["/api/v1/getPdf"].(map[string]interface{})["post"].(map[string]interface{})["requestBody"].(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})["examples"] = examplesMap
		oasDoc["paths"].(map[string]interface{})["/api/v1/getPdf"].(map[string]interface{})["post"].(map[string]interface{})["responses"] = map[string]interface{}{
			"200": map[string]interface{}{
				"description": "PDF file generated successfully",
				"content": map[string]interface{}{
					"application/pdf": map[string]interface{}{
						"schema": map[string]interface{}{
							"type":   "string",
							"format": "binary",
						},
					},
				},
			},
			"400": map[string]interface{}{
				"description": "Bad request",
			},
			"404": map[string]interface{}{
				"description": "Template not found",
			},
			"500": map[string]interface{}{
				"description": "Internal server error",
			},
		}
		oasDoc["paths"].(map[string]interface{})["/api/v1/getPdf"].(map[string]interface{})["tags"] = []string{"Templates"}
		newYmlFile, err := yaml.Marshal(oasDoc)
		if err != nil {
			fmt.Println("Error al escribir el archivo:", err)
			return
		}

		err = os.WriteFile(filePath, newYmlFile, 0644)
		if err != nil {
			fmt.Println("Error al escribir el archivo:", err)
			return
		}

		fmt.Println("Contenido de /api/v1/getPdf actualizado exitosamente")
	}
}
