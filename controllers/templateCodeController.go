package controllers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"templates/controllers/response"
	"templates/database"
	"templates/middlewares"
	"templates/models"
	core "templates/models/shared"
	"templates/services"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/code128"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/django/v3"
	"gorm.io/gorm"
)

type TemplateController struct {
	TemplateService services.TemplateServiceInterface
}

func InitTemplateEngine() *django.Engine {
	// Crear una nueva instancia del motor de templates
	engine := django.New("./templates", ".html")

	// Configuraciones opcionales
	engine.Reload(true) // Recargar templates en cada petición (útil en desarrollo)
	engine.Debug(true)  // Modo debug

	return engine
}
func (tc *TemplateController) PostTemplates(c *fiber.Ctx) error {
	var filter core.FilterRequestModel
	if err := c.BodyParser(&filter); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Invalid input",
		})
	}

	responseData, err := tc.TemplateService.GetDatatable(&filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
		})
	}

	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    responseData,
	})
}

func (tc *TemplateController) GetTemplates(c *fiber.Ctx) error {
	var template *[]models.Template
	// if err := database.DB.Find(&template).Error; err != nil {
	template, err := tc.TemplateService.GetAllTemplates()
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Template not found." + err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    template,
	})
}
func (tc *TemplateController) GetTemplateAntes(c *fiber.Ctx) error {
	name := c.Params("name")

	var template *models.Template
	template, err := tc.TemplateService.GetTemplateByName(name)
	// if err := database.DB.Debug().Where("name = ?", name).Find(&template).Error; err != nil {
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Template not found." + err.Error(),
			Data:    nil,
		})
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    template,
	})
}
func (tc *TemplateController) GetTemplate(c *fiber.Ctx) error {
	name := c.Params("name")
	var template *models.Template

	template, err := tc.TemplateService.GetTemplateByName(name)
	// Buscar un solo registro con First
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Si no se encuentra el registro, devolvemos un mensaje más claro
			// return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			// 	"error":   "Template no encontrado",
			// 	"message": fmt.Sprintf("No existe un template con el nombre '%s'", name),
			// })
			return c.JSON(response.ResponseHTTP{
				Success: true,
				Message: "success",
				Data:    nil,
			})
		}
		fmt.Println(err)
		// Otro tipo de error (problema en la consulta, conexión, etc.)
		// return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		// 	"error":   "Error al buscar el template",
		// 	"message": err.Error(),
		// })
		return c.JSON(response.ResponseHTTP{
			Success: true,
			Message: "error",
			Data:    err.Error(),
		})
	}

	// Si todo está bien, devolver el template encontrado
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    template,
	})
}
func (tc *TemplateController) GetTemplateId(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		// Handle the error when converting the string to int
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Invalid id",
			Data:    nil,
		})
	}
	var template *models.Template

	template, err = tc.TemplateService.GetTemplateById(id)
	// Buscar un solo registro con First
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(response.ResponseHTTP{
				Success: true,
				Message: "success",
				Data:    nil,
			})
		}
	}
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "success",
		Data:    template,
	})
}
func (tc *TemplateController) TemplateSave(c *fiber.Ctx) error {
	var template models.Template
	if err := c.BodyParser(&template); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	err := tc.TemplateService.TemplateSave(&template)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Error saving template. " + err.Error(),
			Data:    nil,
		})
	}
	Yml()
	c.Status(fiber.StatusCreated)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Template saved successfully",
		Data:    template,
	})
}

func (tc *TemplateController) UpdateTemplate(c *fiber.Ctx) error {
	var template models.Template
	if err := c.BodyParser(&template); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}

	err := tc.TemplateService.UpdateTemplate(&template, template.Name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ResponseHTTP{
			Success: false,
			Message: "Error updating template. " + err.Error(),
			Data:    nil,
		})
	}
	Yml()
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Template updated successfully",
		Data:    template,
	})
}

// GetPdf genera un PDF desde una plantilla con datos
//
// @Summary Generar PDF
// @Description Genera un archivo PDF basado en la plantilla y datos proporcionados
// @Tag Templates
// @Accept json
// @Produce application/pdf
// @Param data body dto.PdfRequest true "Datos del PDF, incluye nombre de plantilla y arreglo de data"
// @Produce application/pdf
// @Success 200 {string} file
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/getPdf [post]
func (tc *TemplateController) GetPdf(c *fiber.Ctx) error {
	// Parse request body
	applyCookie := &middlewares.ApplyCookieStruct{
		CookieId: &middlewares.CookieStruct{},
	}
	userId := applyCookie.Cookie(c)
	fmt.Println(userId)
	activityLog := &ActivityLogController{
		ActivityLogService: &services.ActivityLogService{},
	}
	var data map[string]interface{}
	erro := c.BodyParser(&data)
	jsonData, _ := json.Marshal(data)
	if erro != nil {
		// if err := c.BodyParser(&data); err != nil {
		// jsonData, _ := json.Marshal(data)
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error parsing request body")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Error parsing request body",
		})
	}

	var template *models.Template
	template, err := tc.TemplateService.GetTemplateByName(data["name"].(string))
	if err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Template not found")
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Template not found",
		})
	}

	// Asumiendo que 'template.Format' es un string JSON almacenado en la BD
	jsonString := strings.ReplaceAll(template.Format, "'", `"`)

	var formatData models.FormatPage

	err = json.Unmarshal([]byte(jsonString), &formatData)
	if err != nil {
		fmt.Println("Error al parsear el formato:", err)
	}
	fmt.Println("formatData.Width: \n", formatData.Width)

	// Crear directorio temporal para el template
	tempDir, err := os.MkdirTemp("", "template_*")
	if err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error creating temporary directory")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error creating temporary directory",
		})
	}
	defer os.RemoveAll(tempDir)
	templatesDir := "./templates"

	body := template.Body
	re := regexp.MustCompile(`\{\{(.*?)\}\}`)
	body = re.ReplaceAllStringFunc(body, func(s string) string {
		return "{{item." + s[2:len(s)-2] + "}}"
	})
	// Crear archivo temporal para el template
	templatePath := filepath.Join(templatesDir, "template.html")
	if err := os.WriteFile(templatePath, []byte("{% extends \"templateBase.html\" %}{% block content %}<div class=\"pages\">"+body+"</div>{% endblock %}"), 0644); err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error writing template file")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error writing template file",
		})
	}

	// Inicializar el motor de templates
	engine := django.New(templatesDir, ".html")

	dataField, ok := data["data"].([]interface{})
	if !ok {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Invalid data format")
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid data format",
		})
	}

	for _, item := range dataField {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		for key, value := range itemMap {
			if strings.HasPrefix(key, "bar") {
				barcode, err := generateBarcode(value.(string))
				if err != nil {
					activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error generating barcode")
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error": "Error generating barcode",
					})
				}
				itemMap[key] = barcode
			}
		} /*
			if barcode, ok := itemMap["barcode"]; ok {
				barcode, err = generateBarcode(itemMap["barcode"].(string))
				if err != nil {
					activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error generating barcode")
					return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
						"error": "Error generating barcode",
					})
				}
				itemMap["barcode"] = barcode
			}*/
	}

	// fmt.Println("template", template)

	// fmt.Println("template.WidthPage : ", template.WidthPage, "\ntemplate.HeightPage: ", template.HeightPage)
	// fmt.Println("yyyyyyyyy \n ", formatData.WidthPage)

	templateData := fiber.Map{"css": template.Style, "widthPage": formatData.Width, "heightPage": formatData.Height, "format": formatData.Format, "data": dataField}

	fmt.Println(templateData["widthPage"])
	// Renderizar el template
	var buf bytes.Buffer
	if err := engine.Render(&buf, "template", templateData); err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error rendering template"+err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error rendering template " + err.Error(),
		})
	}

	// Crear archivo temporal para el HTML renderizado
	tempHTMLFile, err := os.CreateTemp("", "*.html")
	if err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error creating temporary HTML file")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error creating temporary HTML file",
		})
	}
	defer os.Remove(tempHTMLFile.Name())

	// Escribir el HTML renderizado al archivo temporal
	if _, err = tempHTMLFile.Write(buf.Bytes()); err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error writing to temporary HTML file")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error writing to temporary HTML file",
		})
	}
	tempHTMLFile.Close()

	// Crear archivo temporal para el PDF
	tempPDFFile, err := os.CreateTemp("", "*.pdf")
	if err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, "Error creating temporary PDF file")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error creating temporary PDF file",
		})
	}
	defer os.Remove(tempPDFFile.Name())

	// Generar PDF usando weasyprint
	cmd := exec.Command("weasyprint", tempHTMLFile.Name(), tempPDFFile.Name())
	if err = cmd.Run(); err != nil {
		activityLog.ActivityLog_(userId, "getPdf", "template", 0, jsonData, err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err,
		})
	}
	// Configurar headers de respuesta
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", "inline; filename=invoice.pdf")

	activityLog.ActivityLog_(userId, "getPdf", "template", uint(template.ID), jsonData, "")
	// Enviar el archivo PDF
	return c.SendFile(tempPDFFile.Name())
}

func GetWidget(c *fiber.Ctx) error {
	var widget models.Widget
	if err := database.DB.Find(&widget).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Widgets not found",
		})
	}
	return c.JSON(widget)
}
func generateBarcode(data string) (string, error) {
	if data == "" {
		return "", nil
	}
	// Crear el código de barras (Code128)
	barCode, err := code128.Encode(data)
	if err != nil {
		log.Fatalf("Error al generar el código de barras: %v", err)
		return "", err
	}

	// Cambiar tamaño del código de barras
	scaledBarCode, err := barcode.Scale(barCode, 500, 100) // Aumentar el ancho a 400px
	if err != nil {
		log.Fatalf("Error al escalar el código de barras: %v", err)
		return "", err
	}

	// Convertir a imagen PNG
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, scaledBarCode, nil); err != nil { // Use scaledBarCode directly
		log.Fatalf("Error al codificar el código de barras a JPG: %v", err)
		return "", err
	}

	// Codificar a Base64
	base64Image := base64.StdEncoding.EncodeToString(buf.Bytes())
	return base64Image, nil
}
