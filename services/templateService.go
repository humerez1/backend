package services

import (
	"templates/database"
	"templates/models"
	core "templates/models/shared"
)

type TemplateServiceInterface interface {
	GetTemplateByName(name string) (*models.Template, error)
	GetTemplateById(id int) (*models.Template, error)
	GetAllTemplates() (*[]models.Template, error)
	GetDatatable(filter *core.FilterRequestModel) (*core.ResponseModel, error)
	TemplateSave(template *models.Template) error
	UpdateTemplate(template *models.Template, name string) error
}

type TemplateService struct{}

func (ts *TemplateService) GetTemplateByName(name string) (*models.Template, error) {
	var template models.Template
	err := database.DB.Where("name = ?", name).First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}
func (ts *TemplateService) GetTemplateById(id int) (*models.Template, error) {
	var template models.Template
	err := database.DB.Where("id = ?", id).First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

func (ts *TemplateService) GetAllTemplates() (*[]models.Template, error) {
	var templates []models.Template
	err := database.DB.Find(&templates).Error
	if err != nil {
		return nil, err
	}
	return &templates, nil
}

func (ts *TemplateService) GetDatatable(filter *core.FilterRequestModel) (*core.ResponseModel, error) {
	db := database.DB.Model(&models.Template{})
	offset := (filter.Config.Page - 1) * filter.Config.Rows

	database.ApplyWhere(filter.Filter.Id, "id", db)
	database.ApplyWhere(filter.Filter.Name, "name", db)
	database.ApplyWhere(filter.Filter.Type_Repo, "type_report", db)
	database.ApplyWhere(filter.Filter.Category, "category", db)
	database.ApplyWhere(filter.Filter.Attributes, "attributes", db)
	database.ApplyWhereDate(filter.Filter.Created_at, "created_at", db)
	database.ApplyWhereDate(filter.Filter.Updated_at, "updated_at", db)
	database.ApplyWhere(filter.Filter.Format, "format", db)

	columnMap := map[string]string{
		"id":          "id",
		"name":        "name",
		"category":    "category",
		"type_report": "type_report",
		"created_at":  "created_at",
		"updated_at":  "updated_at",
		"format":      "format",
	}

	if err := database.ProcessOrder(filter.Config.SortField, columnMap, db); err != nil {
		return nil, err
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	var data []models.Template
	if err := db.Offset(offset).Limit(filter.Config.Rows).Find(&data).Error; err != nil {
		return nil, err
	}

	responseData := core.ResponseModel{
		Data: data,
		Metadata: core.MetaData{
			TotalRecords: int(total),
			Page:         filter.Config.Page,
			Rows:         filter.Config.Rows,
		},
	}
	return &responseData, nil
}

func (ts *TemplateService) TemplateSave(template *models.Template) error {
	return database.DB.Save(template).Error
}
func (ts *TemplateService) UpdateTemplate(template *models.Template, name string) error {
	var existingTemplate models.Template
	if err := database.DB.First(&existingTemplate, "name = ?", name).Error; err != nil {
		return err
	}
	existingTemplate.Name = template.Name
	existingTemplate.Body = template.Body
	existingTemplate.Style = template.Style
	existingTemplate.TypeReport = template.TypeReport
	existingTemplate.Category = template.Category
	existingTemplate.Removable = template.Removable
	existingTemplate.Draggable = template.Draggable
	existingTemplate.Copyable = template.Copyable
	existingTemplate.Dropable = template.Dropable
	existingTemplate.Content = template.Content
	existingTemplate.Columns = template.Columns
	existingTemplate.Placeholders = template.Placeholders
	existingTemplate.Data = template.Data
	existingTemplate.Format = template.Format
	existingTemplate.Grape = template.Grape
	existingTemplate.Api = template.Api
	// existingTemplate.TagName = template.TagName
	return database.DB.Save(&existingTemplate).Error
}
