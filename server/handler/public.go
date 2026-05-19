package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"rent-house/config"
	"rent-house/model"

	"github.com/gin-gonic/gin"
)

type PublicHandler struct {
	LinkRepo       *model.SurveyLinkRepo
	SubmissionRepo *model.SubmissionRepo
	Options        *config.SurveyOptions
	Cfg            *config.Config
}

func (h *PublicHandler) Register(r *gin.RouterGroup) {
	r.GET("/public/survey-options", h.OptionsHandler)
	r.GET("/public/survey/:token", h.GetSurvey)
	r.POST("/public/survey/:token", h.SubmitSurvey)
}

func (h *PublicHandler) OptionsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, h.Options)
}

func (h *PublicHandler) GetSurvey(c *gin.Context) {
	token := c.Param("token")
	link, err := h.LinkRepo.GetByToken(token)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "链接无效或已过期"})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "链接无效或已过期"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"valid":  true,
		"token":  link.Token,
		"label":  link.Label,
		"options": h.Options,
	})
}

type submitReq struct {
	Answers      json.RawMessage `json:"answers" binding:"required"`
	ContactName  string          `json:"contact_name"`
	ContactPhone string          `json:"contact_phone"`
}

func (h *PublicHandler) SubmitSurvey(c *gin.Context) {
	token := c.Param("token")
	link, err := h.LinkRepo.GetByToken(token)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "链接无效或已过期"})
		return
	}
	var req submitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请完成调研后提交"})
		return
	}
	sub, err := h.SubmissionRepo.Create(link.AgentID, link.ID, req.Answers, req.ContactName, req.ContactPhone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交失败，请稍后重试"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "提交成功", "id": sub.ID})
}
