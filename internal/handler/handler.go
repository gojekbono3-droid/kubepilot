package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kubepilot/kubepilot/internal/models"
)

type Handler struct {
	clusters []models.Cluster
	pods     []models.Pod
	alerts   []models.Alert
	logs     []models.LogEntry
}

func NewHandler() *Handler {
	return &Handler{
		clusters: []models.Cluster{
			{Name: "prod-us-east", Provider: "AWS EKS", Region: "us-east-1", Status: "Healthy", Version: "v1.29.3", Nodes: 12, Pods: 87, Namespaces: 8,
				CPU: models.Resource{Used: 34.2, Total: 48, Unit: "cores", Percent: 71.2},
				Memory: models.Resource{Used: 98.4, Total: 192, Unit: "GB", Percent: 51.2},
				Storage: models.Resource{Used: 1.2, Total: 4, Unit: "TB", Percent: 30},
			},
			{Name: "staging-eu", Provider: "GKE", Region: "europe-west1", Status: "Warning", Version: "v1.28.7", Nodes: 6, Pods: 42, Namespaces: 5,
				CPU: models.Resource{Used: 18.7, Total: 24, Unit: "cores", Percent: 77.9},
				Memory: models.Resource{Used: 52.1, Total: 96, Unit: "GB", Percent: 54.3},
				Storage: models.Resource{Used: 800, Total: 2000, Unit: "GB", Percent: 40},
			},
			{Name: "dev-local", Provider: "Kind", Region: "local", Status: "Healthy", Version: "v1.30.0", Nodes: 3, Pods: 23, Namespaces: 4,
				CPU: models.Resource{Used: 4.2, Total: 12, Unit: "cores", Percent: 35},
				Memory: models.Resource{Used: 8.6, Total: 24, Unit: "GB", Percent: 35.8},
				Storage: models.Resource{Used: 120, Total: 500, Unit: "GB", Percent: 24},
			},
		},
		pods: []models.Pod{
			{Name: "api-gateway-7f8d9-x2k4l", Namespace: "production", Status: "Running", Restarts: 0, CPU: "120m", Memory: "256Mi", Node: "node-01", Age: "5d"},
			{Name: "user-service-6b5c4-p9m2n", Namespace: "production", Status: "Running", Restarts: 2, CPU: "85m", Memory: "512Mi", Node: "node-02", Age: "3d"},
			{Name: "payment-worker-3a2b1-k8j7h", Namespace: "production", Status: "Running", Restarts: 0, CPU: "200m", Memory: "1Gi", Node: "node-03", Age: "7d"},
			{Name: "ml-inference-gpu-r5t6y", Namespace: "ml", Status: "Running", Restarts: 1, CPU: "2", Memory: "8Gi", Node: "gpu-node-01", Age: "2d"},
			{Name: "redis-cache-0", Namespace: "infra", Status: "Running", Restarts: 0, CPU: "50m", Memory: "128Mi", Node: "node-01", Age: "14d"},
			{Name: "batch-processor-u7i8o", Namespace: "jobs", Status: "Pending", Restarts: 0, CPU: "0", Memory: "0", Node: "unscheduled", Age: "5m"},
			{Name: "monitoring-stack-prometheus", Namespace: "monitoring", Status: "Running", Restarts: 3, CPU: "300m", Memory: "2Gi", Node: "node-04", Age: "10d"},
		},
		alerts: []models.Alert{
			{Severity: "Critical", Message: "Pod batch-processor stuck in Pending for 5m — insufficient CPU", Source: "Scheduler", Timestamp: "14:32:05", Namespace: "jobs"},
			{Severity: "Warning", Message: "CPU utilization on staging-eu exceeds 75% threshold", Source: "HPA", Timestamp: "14:28:12", Namespace: "default"},
			{Severity: "Warning", Message: "Prometheus restart count (3) exceeds threshold in last 24h", Source: "Liveness", Timestamp: "13:15:44", Namespace: "monitoring"},
			{Severity: "Info", Message: "Horizontal Pod Autoscaler scaled user-service from 3 to 5 replicas", Source: "HPA", Timestamp: "12:45:00", Namespace: "production"},
			{Severity: "Info", Message: "Node gpu-node-01 joined cluster successfully", Source: "NodeController", Timestamp: "09:30:22", Namespace: "kube-system"},
		},
		logs: []models.LogEntry{
			{Timestamp: "14:32:05", Level: "ERROR", Source: "scheduler", Message: "Failed to schedule pod batch-processor: insufficient cpu", Namespace: "jobs"},
			{Timestamp: "14:31:58", Level: "INFO", Source: "hpa", Message: "Scaling user-service to 5 replicas (CPU: 82%)", Namespace: "production"},
			{Timestamp: "14:30:12", Level: "WARN", Source: "kubelet", Message: "Container prometheus restarted 3x in 1h", Namespace: "monitoring"},
			{Timestamp: "14:28:45", Level: "INFO", Source: "deployment", Message: "Rolling update api-gateway completed successfully", Namespace: "production"},
			{Timestamp: "14:25:33", Level: "ERROR", Source: "dns", Message: "DNS resolution timeout for service user-service.production.svc", Namespace: "production"},
			{Timestamp: "14:22:10", Level: "INFO", Source: "hpa", Message: "CPU metric: ml-inference 45% — within threshold", Namespace: "ml"},
			{Timestamp: "14:20:01", Level: "WARN", Source: "node", Message: "Memory pressure detected on node-03 (87% used)", Namespace: "kube-system"},
		},
	}
}

func (h *Handler) Dashboard(c *gin.Context) {
	stats := map[string]int{"clusters": len(h.clusters), "pods": len(h.pods), "alerts": len(h.alerts)}
	c.HTML(http.StatusOK, "dashboard.html", gin.H{"clusters": h.clusters, "pods": h.pods, "alerts": h.alerts, "stats": stats})
}

func (h *Handler) ClusterDetail(c *gin.Context) {
	name := c.Param("name")
	for _, cl := range h.clusters {
		if cl.Name == name {
			c.HTML(http.StatusOK, "cluster.html", gin.H{"cluster": cl, "pods": h.pods, "alerts": h.alerts})
			return
		}
	}
	c.String(404, "Cluster not found")
}

func (h *Handler) PodsView(c *gin.Context) {
	c.HTML(http.StatusOK, "pods.html", gin.H{"pods": h.pods, "alerts": h.alerts})
}

func (h *Handler) LogsView(c *gin.Context) {
	c.HTML(http.StatusOK, "logs.html", gin.H{"logs": h.logs, "alerts": h.alerts})
}

func (h *Handler) APICluster(c *gin.Context) { c.JSON(200, h.clusters) }
func (h *Handler) APIPods(c *gin.Context)     { c.JSON(200, h.pods) }
func (h *Handler) APIAlerts(c *gin.Context)   { c.JSON(200, h.alerts) }
func (h *Handler) APIAnalyze(c *gin.Context) {
	c.JSON(200, gin.H{
		"analysis": "AI Analysis: The batch-processor pod is stuck in Pending state due to insufficient CPU resources on the cluster. Recommendation: scale up node-03 or reduce resource requests for other pods in the jobs namespace. The 3 Prometheus restarts suggest a memory leak — recommend increasing memory limit from 2Gi to 4Gi.",
		"recommendations": []string{
			"Scale prod-us-east cluster by 2 nodes to handle batch workloads",
			"Increase Prometheus memory limit to 4Gi",
			"Investigate DNS resolution timeouts in production namespace",
		},
	})
}
