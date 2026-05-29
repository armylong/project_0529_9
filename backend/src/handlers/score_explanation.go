package handlers

import (
	"channel-dispute-workbench/src/services"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
)

type ScoreExplanationHandler struct {
	service *services.ScoreCalculationService
}

func NewScoreExplanationHandler(service *services.ScoreCalculationService) *ScoreExplanationHandler {
	return &ScoreExplanationHandler{service: service}
}

type CalculateRequest struct {
	CaseNo        string `json:"caseNo" binding:"required"`
	RuleVersionNo string `json:"ruleVersionNo" binding:"required"`
}

func (h *ScoreExplanationHandler) GetByCaseNo(c *gin.Context) {
	caseNo := c.Param("caseNo")
	
	scoreExplanation, err := h.service.GetByCaseNo(caseNo)
	if err != nil {
		utils.NotFound(c, "Score explanation not found")
		return
	}
	
	utils.Success(c, scoreExplanation)
}

func (h *ScoreExplanationHandler) Calculate(c *gin.Context) {
	var req CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "Invalid request body")
		return
	}
	
	scoreExplanation, err := h.service.Calculate(req.CaseNo, req.RuleVersionNo)
	if err != nil {
		utils.InternalError(c, "Failed to calculate score")
		return
	}
	
	utils.Created(c, scoreExplanation)
}

func (h *ScoreExplanationHandler) Recalculate(c *gin.Context) {
	caseNo := c.Param("caseNo")
	
	ruleVersionNo := c.Query("ruleVersionNo")
	if ruleVersionNo == "" {
		utils.BadRequest(c, "Rule version number is required")
		return
	}
	
	scoreExplanation, err := h.service.Recalculate(caseNo, ruleVersionNo)
	if err != nil {
		utils.InternalError(c, "Failed to recalculate score")
		return
	}
	
	utils.Success(c, scoreExplanation)
}
