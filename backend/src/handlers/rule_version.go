package handlers

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/services"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
	"strconv"
)

type RuleVersionHandler struct {
	service *services.RuleVersionService
}

func NewRuleVersionHandler(service *services.RuleVersionService) *RuleVersionHandler {
	return &RuleVersionHandler{service: service}
}

func (h *RuleVersionHandler) List(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c)
	
	ruleVersions, total, err := h.service.List(page, pageSize)
	if err != nil {
		utils.InternalError(c, "Failed to fetch rule versions")
		return
	}
	
	utils.Paginate(c, ruleVersions, total, page, pageSize)
}

func (h *RuleVersionHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	ruleVersion, err := h.service.Get(uint(id))
	if err != nil {
		utils.NotFound(c, "Rule version not found")
		return
	}
	
	utils.Success(c, ruleVersion)
}

func (h *RuleVersionHandler) Create(c *gin.Context) {
	var ruleVersion models.RuleVersion
	if err := c.ShouldBindJSON(&ruleVersion); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Create(&ruleVersion); err != nil {
		utils.InternalError(c, "Failed to create rule version")
		return
	}
	
	utils.Created(c, ruleVersion)
}

func (h *RuleVersionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	var ruleVersion models.RuleVersion
	if err := c.ShouldBindJSON(&ruleVersion); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	if err := h.service.Update(uint(id), &ruleVersion); err != nil {
		utils.InternalError(c, "Failed to update rule version")
		return
	}
	
	utils.Success(c, ruleVersion)
}

func (h *RuleVersionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	if err := h.service.Delete(uint(id)); err != nil {
		utils.InternalError(c, "Failed to delete rule version")
		return
	}
	
	utils.Success(c, gin.H{"message": "Rule version deleted"})
}

func (h *RuleVersionHandler) PreviewImpact(c *gin.Context) {
	id := c.Param("id")
	
	ruleVersion, err := h.service.Get(uint(id))
	if err != nil {
		utils.NotFound(c, "Rule version not found")
		return
	}
	
	caseNo := c.Query("caseNo")
	if caseNo == "" {
		utils.BadRequest(c, "Case number is required")
		return
	}
	
	impact, err := h.service.PreviewImpact(ruleVersion.RuleVersionNo, caseNo)
	if err != nil {
		utils.InternalError(c, "Failed to preview impact")
		return
	}
	
	utils.Success(c, impact)
}
