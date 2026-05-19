package handler

import (
	"net/http"
	"strconv"
	"strings"

	"rent-house/config"
	"rent-house/middleware"
	"rent-house/model"

	"github.com/gin-gonic/gin"
)

type AgentHandler struct {
	AgentRepo      *model.AgentRepo
	LinkRepo       *model.SurveyLinkRepo
	SubmissionRepo *model.SubmissionRepo
	Cfg            *config.Config
}

func (h *AgentHandler) Register(r *gin.RouterGroup) {
	r.GET("/agent/me", h.Me)
	r.POST("/survey-links", h.CreateLink)
	r.GET("/survey-links", h.ListLinks)
	r.GET("/submissions", h.ListSubmissions)
	r.GET("/submissions/:id", h.GetSubmission)
	r.PATCH("/submissions/:id", h.UpdateSubmission)
}

func (h *AgentHandler) Me(c *gin.Context) {
	agentID := middleware.GetAgentID(c)
	agent, err := h.AgentRepo.GetByID(agentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, agent)
}

type createLinkReq struct {
	Label string `json:"label"`
}

func (h *AgentHandler) CreateLink(c *gin.Context) {
	var req createLinkReq
	_ = c.ShouldBindJSON(&req)
	agentID := middleware.GetAgentID(c)
	link, err := h.LinkRepo.Create(agentID, req.Label)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	link.URL = h.buildSurveyURL(c, link.Token)
	c.JSON(http.StatusCreated, link)
}

func (h *AgentHandler) ListLinks(c *gin.Context) {
	agentID := middleware.GetAgentID(c)
	links, err := h.LinkRepo.ListByAgent(agentID, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	for i := range links {
		links[i].URL = h.buildSurveyURL(c, links[i].Token)
	}
	c.JSON(http.StatusOK, links)
}

func (h *AgentHandler) ListSubmissions(c *gin.Context) {
	agentID := middleware.GetAgentID(c)
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	list, total, err := h.SubmissionRepo.ListByAgent(agentID, status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total, "page": page, "page_size": pageSize})
}

func (h *AgentHandler) GetSubmission(c *gin.Context) {
	agentID := middleware.GetAgentID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	sub, err := h.SubmissionRepo.GetByID(id, agentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}
	c.JSON(http.StatusOK, sub)
}

type updateSubmissionReq struct {
	Status    string `json:"status"`
	AgentNote string `json:"agent_note"`
}

func (h *AgentHandler) UpdateSubmission(c *gin.Context) {
	var req updateSubmissionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	agentID := middleware.GetAgentID(c)
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	sub, err := h.SubmissionRepo.Update(id, agentID, req.Status, req.AgentNote)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "更新失败"})
		return
	}
	c.JSON(http.StatusOK, sub)
}

func (h *AgentHandler) buildSurveyURL(c *gin.Context, token string) string {
	if h.Cfg.PublicBaseURL != "" {
		return strings.TrimRight(h.Cfg.PublicBaseURL, "/") + "/s/" + token
	}
	scheme := "http"
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host + "/s/" + token
}
