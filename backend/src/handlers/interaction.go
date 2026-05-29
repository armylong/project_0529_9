package handlers

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

type InteractionHandler struct {
	service *services.InteractionService
}

func NewInteractionHandler(service *services.InteractionService) *InteractionHandler {
	return &InteractionHandler{service: service}
}

func (h *InteractionHandler) List(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)
	
	interactions, total, err := h.service.List(page, pageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch interactions")
		return
	}
	
	utils.Paginate(c, interactions, total, page, pageSize)
}

func (h *InteractionHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	interaction, err := h.service.Get(uint(id))
	if err != nil {
		utils.NotFound(c, "Interaction not found")
		return
	}
	
	utils.Success(c, interaction)
}

func (h *InteractionHandler) Create(c *gin.Context) {
	var interaction models.Interaction
	if err := c.ShouldBindJSON(&interaction); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Create(&interaction); err != nil {
		utils.InternalError(c, "Failed to create interaction")
		return
	}
	
	utils.Created(c, interaction)
}

func (h *InteractionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	var interaction models.Interaction
	if err := c.ShouldBindJSON(&interaction); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Update(uint(id), &interaction); err != nil {
		utils.InternalError(c, "Failed to update interaction")
		return
	}
	
	utils.Success(c, interaction)
}

func (h *InteractionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	if err := h.service.Delete(uint(id)); err != nil {
		utils.InternalError(c, "Failed to delete interaction")
		return
	}
	
	utils.Success(c, gin.H{"message": "Interaction deleted"})
}
