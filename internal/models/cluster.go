package models

type Cluster struct {
	Name       string   `json:"name"`
	Provider   string   `json:"provider"`
	Region     string   `json:"region"`
	Status     string   `json:"status"`
	Version    string   `json:"version"`
	Nodes      int      `json:"nodes"`
	Pods       int      `json:"pods"`
	Namespaces int      `json:"namespaces"`
	CPU        Resource `json:"cpu"`
	Memory     Resource `json:"memory"`
	Storage    Resource `json:"storage"`
}

type Resource struct {
	Used    float64 `json:"used"`
	Total   float64 `json:"total"`
	Unit    string  `json:"unit"`
	Percent float64 `json:"percent"`
}

type Pod struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Restarts  int    `json:"restarts"`
	CPU       string `json:"cpu"`
	Memory    string `json:"memory"`
	Node      string `json:"node"`
	Age       string `json:"age"`
}

type Alert struct {
	Severity  string `json:"severity"`
	Message   string `json:"message"`
	Source    string `json:"source"`
	Timestamp string `json:"timestamp"`
	Namespace string `json:"namespace"`
}

type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Source    string `json:"source"`
	Message   string `json:"message"`
	Namespace string `json:"namespace"`
}
