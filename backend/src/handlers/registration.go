package handlers

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

type RegistrationHandler struct {
	service *services.RegistrationService
}

func NewRegistrationHandler(service *services.RegistrationService) *RegistrationHandler {
	return &RegistrationHandler{service: service}
}

func (h *RegistrationHandler) List(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)
	
	registrations, total, err := h.service.List(page, pageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch registrations")
		return
	}
	
	utils.Paginate(c, registrations, total, page, pageSize)
}

func (h *RegistrationHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	registration, err := h.service.Get(uint(id))
	if err != nil {
		utils.NotFound(c, "Registration not found")
		return
	}
	
	utils.Success(c, registration)
}

func (h *RegistrationHandler) Create(c *gin.Context) {
	var registration models.Registration
	if err := c.ShouldBindJSON(&registration); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Create(&registration); err != nil {
		utils.InternalError(c, "Failed to create registration")
		return
	}
	
	utils.Created(c, registration)
}

func (h *RegistrationHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	var registration models.Registration
	if err := c.ShouldBindJSON(&registration); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Update(uint(id), &registration); err != nil {
		utils.InternalError(c, "Failed to update registration")
		return
	}
	
	utils.Success(c, registration)
}

func (h *RegistrationHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	if err := h.service.Delete(uint(id)); err != nil {
		utils.InternalError(c, "Failed to delete registration")
		return
	}
	
	utils.Success(c, gin.H{"message": "Registration deleted"})
}
