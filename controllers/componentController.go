package controllers

import (
	"templates/controllers/response"
	"templates/models"
	"templates/services"

	"github.com/gofiber/fiber/v2"
)

type ComponentController struct {
	ComponentService services.ComponentServiceInterface
}

func (cc *ComponentController) GetComponents(c *fiber.Ctx) error {
	var components []models.Component
	components, err := cc.ComponentService.GetComponents()
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Components not found" + err.Error(),
			Data:    nil,
		})
	}

	// var receivedData interface{}

	// Parsear el cuerpo de la solicitud a la estructura
	/*if err := c.BodyParser(&receivedData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Invalid request data" + err.Error(),
			Data:    nil,
		})
	}*/

	// Verificar que los datos han sido recibidos correctamente
	// fmt.Printf("Received Data: %+v\n", receivedData)

	/*for i, component := range components {
		columns := strings.ReplaceAll(component.Columns, "'", "")
		columns = strings.ReplaceAll(columns, "{", "")
		columns = strings.ReplaceAll(columns, "}", "")
		columnKeys := strings.Split(columns, ",")

		dataExternMap := make(map[string]interface{})
		data, _ := json.Marshal(receivedData)
		json.Unmarshal(data, &dataExternMap)

		dataArray := []map[string]interface{}{}

		newDataItem := make(map[string]interface{})

		for _, key := range columnKeys {
			key = strings.TrimSpace(key)

			if value, exists := dataExternMap[key]; exists {
				// if key == "barcode" {
				// 	barcodeImage, _ := generateBarcode(fmt.Sprintf("%v", value))
				// 	newDataItem[key] = barcodeImage
				// } else {
				if key == "barcode" {
					barcodeImage, _ := generateBarcode(fmt.Sprintf("%v", value))
					newDataItem[key] = barcodeImage
				} else {
					newDataItem[key] = fmt.Sprintf("%v", value)
				}
			}
		}
		dataArray = append(dataArray, newDataItem)

		jsonData, err := json.Marshal(dataArray)
		if err != nil {
			fmt.Println("error mashalling data array: ", err)
			continue
		}
		components[i].Data = jsonData
	}*/
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    components,
	})
}
