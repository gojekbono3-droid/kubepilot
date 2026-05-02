<div align="center">

# KubePilot

### Kubernetes Cluster Intelligence Dashboard

[![Go 1.22+](https://img.shields.io/badge/go-1.22+-00ADD8.svg?logo=go&logoColor=white)](https://golang.org)
[![Gin](https://img.shields.io/badge/Gin-1.10-green.svg)](https://gin-gonic.com)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

*AI-powered anomaly detection, natural language log querying, auto-scaling recommendations, and incident root cause analysis for Kubernetes clusters.*

</div>

## Problem

Kubernetes monitoring requires juggling kubectl, Grafana, Prometheus, and PagerDuty. No single pane of glass combines cluster metrics, pod health, log analysis, and AI-powered recommendations.

## Solution

KubePilot unifies multi-cluster visibility with an AI analysis engine that detects anomalies, explains incidents in plain English, and recommends remediation actions.

## Architecture

```
┌─────────────────────────────────────────────┐
│              KubePilot Dashboard             │
│  ┌─────────┐ ┌─────────┐ ┌───────────────┐ │
│  │ Cluster │ │   Pod   │ │  Log Stream   │ │
│  │ Overview│ │ Manager │ │  (Real-time)  │ │
│  └────┬────┘ └────┬────┘ └──────┬────────┘ │
│       └──────────┬──────────────┘           │
│            ┌─────┴──────┐                   │
│            │  AI Engine │                   │
│            │  • Anomaly Detection          │
│            │  • Root Cause Analysis        │
│            │  • Scaling Recommendations    │
│            └────────────┘                   │
└─────────────────────────────────────────────┘
```

## AI Features

- **Anomaly Detection**: Statistical analysis of CPU/memory patterns
- **Root Cause Analysis**: LLM-powered incident explanation
- **Auto-scaling Recommendations**: Predictive scaling suggestions
- **Natural Language Queries**: Ask questions about cluster state

## Quick Start

```bash
git clone https://github.com/gojekbono3-droid/kubepilot.git
cd kubepilot
go run cmd/main.go
# -> http://localhost:5300
```

## API

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/cluster` | GET | Cluster metrics |
| `/api/pods` | GET | Pod status |
| `/api/alerts` | GET | Active alerts |
| `/api/analyze` | POST | AI cluster analysis |

## Structure

```
kubepilot/
  cmd/main.go              # Entry point
  internal/
    handler/handler.go     # HTTP handlers
    models/cluster.go      # Data models
  templates/               # Go HTML templates
  static/css/              # Cool blue dashboard theme
  Dockerfile
```

## License

MIT
