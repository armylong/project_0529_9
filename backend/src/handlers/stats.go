package handlers

import (
	"channel-dispute-workbench/src/models"
	"channel-dispute-workbench/src/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strconv"
)

type StatsHandler struct {
	db *gorm.DB
}

func NewStatsHandler(db *gorm.DB) *StatsHandler {
	return &StatsHandler{db: db}
}

func (h *StatsHandler) Dashboard(c *gin.Context) {
	var totalCases int64
	var pendingCases int64
	var completedCases int64
	var totalRulings int64
	
	h.db.Model(&models.DisputeCase{}).Count(&totalCases)
	h.db.Model(&models.DisputeCase{}).Where("current_stage = ?", "待评分").Count(&pendingCases)
	h.db.Model(&models.DisputeCase{}).Where("current_stage = ?", "已裁定").Count(&completedCases)
	h.db.Model(&models.Ruling{}).Where("is_confirmed = ?", true).Count(&totalRulings)
	
	utils.Success(c, gin.H{
		"totalCases":     totalCases,
		"pendingCases":   pendingCases,
		"completedCases": completedCases,
		"totalRulings":   totalRulings,
	})
}

func (h *StatsHandler) ByRegion(c *gin.Context) {
	type RegionStats struct {
		Region string `json:"region"`
		Count  int64  `json:"count"`
	}
	
	var stats []RegionStats
	h.db.Model(&models.DisputeCase{}).
		Select("region, count(*) as count").
		Group("region").
		Find(&stats)
	
	utils.Success(c, stats)
}

func (h *StatsHandler) ByStage(c *gin.Context) {
	type StageStats struct {
		CurrentStage string `json:"currentStage"`
		Count        int64  `json:"count"`
	}
	
	var stats []StageStats
	h.db.Model(&models.DisputeCase{}).
		Select("current_stage, count(*) as count").
		Group("current_stage").
		Find(&stats)
	
	utils.Success(c, stats)
}

func (h *StatsHandler) ByProductLine(c *gin.Context) {
	type ProductLineStats struct {
		ProductLine string `json:"productLine"`
		Count       int64  `json:"count"`
	}
	
	var stats []ProductLineStats
	h.db.Model(&models.DisputeCase{}).
		Select("product_line, count(*) as count").
		Group("product_line").
		Find(&stats)
	
	utils.Success(c, stats)
}

func (h *StatsHandler) Tasks(c *gin.Context) {
	var tasks []models.EvidenceTask
	h.db.Where("status = ?", "pending").Find(&tasks)
	
	utils.Success(c, tasks)
}

func (h *StatsHandler) CompleteTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequest(c, "Invalid ID")
		return
	}
	
	var task models.EvidenceTask
	if err := h.db.First(&task, id).Error; err != nil {
		utils.NotFound(c, "Task not found")
		return
	}
	
	if err := h.db.Model(&task).Update("status", "completed").Error; err != nil {
		utils.InternalError(c, "Failed to complete task")
		return
	}
	
	utils.Success(c, gin.H{"message": "Task completed"})
}
