package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kubepilot/kubepilot/internal/handler"
)

func main() {
	r := gin.Default()

	funcMap := template.FuncMap{
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
		"statusColor": func(s string) string {
			switch s {
			case "Running", "Healthy":
				return "#34d399"
			case "Pending", "Warning":
				return "#fbbf24"
			case "Failed", "Critical":
				return "#f87171"
			default:
				return "#94a3b8"
			}
		},
	}

	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
	r.SetHTMLTemplate(tmpl)
	r.Static("/static", "./static")

	h := handler.NewHandler()
	r.GET("/", h.Dashboard)
	r.GET("/cluster/:name", h.ClusterDetail)
	r.GET("/pods", h.PodsView)
	r.GET("/logs", h.LogsView)
	r.GET("/api/cluster", h.APICluster)
	r.GET("/api/pods", h.APIPods)
	r.GET("/api/alerts", h.APIAlerts)
	r.POST("/api/analyze", h.APIAnalyze)

	log.Println("KubePilot running on :5300")
	r.Run(":5300")
}

func init() {
	_ = http.StatusOK
}
