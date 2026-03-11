package services

import (
	"fmt"
	"strings"
	"templates/database"
	"templates/models"

	"github.com/gofiber/fiber/v2"
)

type ActivityLogOptions struct {
	Page       int
	First      int
	Rows       int
	Limit      int
	SortField  string
	SortOrder  int
	UserId     uint
	Action     string
	EntityType string
	TimeStamp  string
	// Properties  datatypes.JSON
	Properties  string
	Description string
	User        string
	Application string
	Warehouse   string
}

type ActivityLogInterface interface {
	GetTemplate(template *models.Template, entityID uint) error
	PostActivityLog(activytLog *models.ActivityLog) error
	GetActivityLogs(options ActivityLogOptions, id uint) fiber.Map
}

type ActivityLogService struct{}

func (t *ActivityLogService) GetTemplate(template *models.Template, id uint) error {
	err := database.DB.Model(template).Where("id =?", id).Error
	if err != nil {
		return err
	}
	return nil
}

func (t *ActivityLogService) PostActivityLog(activityLog *models.ActivityLog) error {
	if err := database.DB.Create(activityLog).Error; err != nil {
		return err
	}
	return nil
}

func (t *ActivityLogService) GetActivityLogs(options ActivityLogOptions, id uint) fiber.Map {
	var total int64
	var activityLogs []models.ActivityLog
	order := "ASC"
	if options.SortOrder == -1 {
		order = "DESC"
	}
	query := database.DB.Model(&models.ActivityLog{})
	if options.UserId != 0 {
		query = query.Where("user_id = ?", options.UserId)
	}
	if options.Action != "" {
		query = query.Where("action  ILIKE ?", "%"+options.Action+"%")
	}
	if options.EntityType != "" {
		query = query.Where("entity_type ILIKE ?", "%"+options.EntityType+"%")
	}
	if options.TimeStamp != "" {
		if strings.Contains(options.TimeStamp, "/") {
			arr := strings.Split(options.TimeStamp, "/")
			query = query.Where("timestamp >= ?", arr[0]).Where("timestamp <= ?", arr[1])
		} else {
			query = query.Where("timestamp::text LIKE ?", "%"+options.TimeStamp+"%")
		}
	}
	if options.Properties != "" {
		query = query.Where("properties ILIKE ?", "%"+options.Properties+"%")
	}
	if options.Description != "" {
		query = query.Where("description ILIKE ?", "%"+options.Description+"%")
	}
	if options.User != "" {
		query = query.Where("user ILIKE ?", "%"+options.User+"%")
	}
	if options.Application != "" {
		query = query.Where("application ILIKE ?", "%"+options.Application+"%")
	}
	if options.Warehouse != "" {
		query = query.Where("warehouse ILIKE ?", "%"+options.Warehouse+"%")
	}
	err := query.Order(fmt.Sprintf("%s %s", options.SortField, order)).Limit(options.Rows).Offset(options.First).Find(&activityLogs).Error
	if err != nil {
		return fiber.Map{
			"error": err,
		}
	}
	query.Count(&total)
	return fiber.Map{
		"data":  activityLogs,
		"total": total,
		"page":  options.Page,
		"limit": options.Limit,
	}
}
