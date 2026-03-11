package dto

type PdfRequest struct {
	Name string                   `json:"name"`
	Data []map[string]interface{} `json:"data" swaggertype:"object"`
}
