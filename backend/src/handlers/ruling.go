package handlers

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

type RulingHandler struct {
	service         *services.RulingService
	evidenceService *services.EvidenceFreezeService
}

func NewRulingHandler(service *services.RulingService, evidenceService *services.EvidenceFreezeService) *RulingHandler {
	return &RulingHandler{
		service:         service,
		evidenceService: evidenceService,
	}
}

func (h *RulingHandler) List(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)
	
	rulings, total, err := h.service.List(page, pageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch rulings")
		return
	}
	
	utils.Paginate(c, rulings, total, page, pageSize)
}

func (h *RulingHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	ruling, err := h.service.Get(uint(id))
	if err != nil {
		utils.NotFound(c, "Ruling not found")
		return
	}
	
	utils.Success(c, ruling)
}

func (h *RulingHandler) Create(c *gin.Context) {
	var ruling models.Ruling
	if err := c.ShouldBindJSON(&ruling); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Create(&ruling); err != nil {
		utils.InternalError(c, "Failed to create ruling")
		return
	}
	
	utils.Created(c, ruling)
}

func (h *RulingHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	var ruling models.Ruling
	if err := c.ShouldBindJSON(&ruling); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Update(uint(id), &ruling); err != nil {
		utils.InternalError(c, "Failed to update ruling")
		return
	}
	
	utils.Success(c, ruling)
}

func (h *RulingHandler) Confirm(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	if err := h.service.Confirm(uint(id)); err != nil {
		utils.InternalError(c, "Failed to confirm ruling: "+err.Error())
		return
	}
	
	utils.Success(c, gin.H{"message": "Ruling confirmed and evidence frozen"})
}
