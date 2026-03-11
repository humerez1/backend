package controllers

import (
	"fmt"
	"strconv"
	"templates/controllers/response"
	"templates/middlewares"
	"templates/models"
	"templates/services"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/datatypes"
)

type ActivityLogController struct {
	ActivityLogService services.ActivityLogInterface
}

func (alc *ActivityLogController) ActivityLog_(userID uint, action string, entityType string, entityID uint, properties datatypes.JSON, description string) error {
	logEntry := models.ActivityLog{
		UserID:      userID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Timestamp:   time.Now(),
		Properties:  properties,
		Description: description,
	}
	err := alc.ActivityLogService.PostActivityLog(&logEntry)
	if err != nil {
		return err
	}
	return nil
}

func (alc *ActivityLogController) ActivityLogApi_(userID uint, action string, entityType string, entityID uint, properties datatypes.JSON, description string, user string, application string, warehouse string) error {
	logEntry := models.ActivityLog{
		UserID:      userID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Timestamp:   time.Now(),
		Properties:  properties,
		Description: description,
		User:        user,
		Application: application,
		Warehouse:   warehouse,
	}
	err := alc.ActivityLogService.PostActivityLog(&logEntry)
	if err != nil {
		return err
	}
	return nil
}

func (alc *ActivityLogController) AllActivityLogs(c *fiber.Ctx) error {
	applyAuthMiddleware := middlewares.ApplyIsAuthorizedStruct{
		IsAuthorize: &middlewares.IsAuthorizedStruct{},
	}
	userId, err := applyAuthMiddleware.IsAuthorized(c, "activityLogs")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ResponseHTTP{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
	}
	fmt.Println(userId)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	first, _ := strconv.Atoi(c.Query("first"))
	rows, _ := strconv.Atoi(c.Query("rows"))
	fmt.Println(c.Query("sortField"))
	sortField := c.Query("sortField")
	sortOrder, _ := strconv.Atoi(c.Query("sortOrder"))
	userId_, _ := strconv.Atoi(c.Query("userId"))
	action := c.Query("action")
	entityType := c.Query("entity_Type")
	timeStamp := c.Query("timeStamp")
	properties := c.Query("properties")
	description := c.Query("description")
	user := c.Query("user")
	application := c.Query("application")
	warehouse := c.Query("warehouse")
	queryOptions := services.ActivityLogOptions{
		Page:        page,
		First:       first,
		Rows:        rows,
		Limit:       rows,
		SortField:   sortField,
		SortOrder:   sortOrder,
		UserId:      uint(userId_),
		Action:      action,
		EntityType:  entityType,
		TimeStamp:   timeStamp,
		Properties:  properties,
		Description: description,
		User:        user,
		Application: application,
		Warehouse:   warehouse,
	}
	activityLog := alc.ActivityLogService.GetActivityLogs(queryOptions, userId)
	return c.JSON(response.ResponseHTTP{
		Success: true,
		Message: "Activity Logs retrieved successfully",
		Data:    activityLog,
	})
}
