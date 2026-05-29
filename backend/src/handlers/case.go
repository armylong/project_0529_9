package handlers

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

type CaseHandler struct {
	service *services.CaseService
}

func NewCaseHandler(service *services.CaseService) *CaseHandler {
	return &CaseHandler{service: service}
}

func (h *CaseHandler) List(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)
	
	cases, total, err := h.service.List(page, pageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch cases")
		return
	}
	
	utils.Paginate(c, cases, total, page, pageSize)
}

func (h *CaseHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	case_, err := h.service.Get(uint(id))
	if err != nil {
		utils.NotFound(c, "Case not found")
		return
	}
	
	utils.Success(c, case_)
}

func (h *CaseHandler) Create(c *gin.Context) {
	var case_ models.DisputeCase
	if err := c.ShouldBindJSON(&case_); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Create(&case_); err != nil {
		utils.InternalError(c, "Failed to create case")
		return
	}
	
	utils.Created(c, case_)
}

func (h *CaseHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	var case_ models.DisputeCase
	if err := c.ShouldBindJSON(&case_); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Update(uint(id), &case_); err != nil {
		utils.InternalError(c, "Failed to update case")
		return
	}
	
	utils.Success(c, case_)
}

func (h *CaseHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	if err := h.service.Delete(uint(id)); err != nil {
		utils.InternalError(c, "Failed to delete case")
		return
	}
	
	utils.Success(c, gin.H{"message": "Case deleted"})
}

func (h *CaseHandler) GetRegistrations(c *gin.Context) {
	caseNo := c.Param("id")
	
	registrations, err := h.service.GetRegistrations(caseNo)
	if err != nil {
		utils.InternalError(c, "Failed to fetch registrations")
		return
	}
	
	utils.Success(c, registrations)
}

func (h *CaseHandler) GetInteractions(c *gin.Context) {
	caseNo := c.Param("id")
	
	interactions, err := h.service.GetInteractions(caseNo)
	if err != nil {
		utils.InternalError(c, "Failed to fetch interactions")
		return
	}
	
	utils.Success(c, interactions)
}

func (h *CaseHandler) GetTimeline(c *gin.Context) {
	caseNo := c.Param("id")
	
	timeline, err := h.service.GetTimeline(caseNo)
	if err != nil {
		utils.InternalError(c, "Failed to fetch timeline")
		return
	}
	
	utils.Success(c, timeline)
}
