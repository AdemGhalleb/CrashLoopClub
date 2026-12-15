# CrashLoopClub

**A containerized uptime monitoring platform built with Go, Docker, Kubernetes, Prometheus, and Grafana.**

Because apparently keeping things alive is harder than it looks.

CrashLoopClub monitors external HTTP/HTTPS endpoints, tracks availability and response times, persists monitoring results in PostgreSQL, and exposes application metrics for observability.

The project explores backend engineering, containerization, Kubernetes orchestration, persistent storage, and infrastructure monitoring through a hands-on implementation.
## Screenshots

### Grafana Dashboard
![Grafana Dashboard](docs/grafana.png)

### Kubernetes Deployment
![Kubernetes Pods](docs/pods.png)

### Prometheus Targets
![Prometheus Targets](docs/prometheus.png)
## Architecture

```mermaid
flowchart TB
    User[User] --> API[Go REST API]
    API --> DB[(PostgreSQL)]
    Worker[Go Monitoring Worker] --> Targets[(Monitoring Targets)]
    Worker --> External[External Websites]
    Worker --> Results[(Check Results)]
    DB --- Targets
    DB --- Results
    Worker --> Metrics[/Prometheus Metrics :9090/]
    Metrics --> Prom[Prometheus]
    Prom --> Grafana[Grafana Dashboard]
```

## Features

- **HTTP monitoring:** Checks external endpoints and records their availability.
- **Concurrent execution:** Performs URL checks concurrently with a bounded worker pool.
- **Response time tracking:** Measures HTTP request duration.
- **Persistent storage:** Stores monitoring targets and check history in PostgreSQL.
- **Background scheduling:** Executes monitoring checks every 30 seconds.
- **Health checks:** Exposes liveness and readiness endpoints.
- **Containerization:** Uses multi-stage Docker builds to produce lightweight images.
- **Container orchestration:** Deploys the API, worker, and database on Kubernetes.
- **Observability:** Exposes Prometheus metrics and visualizes them through Grafana.

## Technology Stack

| Category | Technologies |
|---|---|
| Backend | Go |
| Database | PostgreSQL |
| Containerization | Docker, Docker Compose |
| Orchestration | Kubernetes, kind |
| Metrics | Prometheus |
| Visualization | Grafana |
| Configuration | ConfigMaps, Secrets |
| Storage | Kubernetes PersistentVolumeClaims |

## Architecture Components

| Component | Responsibility |
|---|---|
| API | Handles HTTP requests and monitoring target management |
| Worker | Periodically checks registered endpoints |
| PostgreSQL | Stores targets and monitoring history |
| Prometheus | Scrapes application metrics |
| Grafana | Visualizes monitoring metrics |

## Monitoring Metrics

The worker exposes a Prometheus-compatible endpoint at `/metrics` on port `9090`.

Implemented metrics include:

- `crashloop_checks_total`: Total checks, labelled by outcome (`up` or `down`).
- `crashloop_check_duration_seconds`: Histogram of URL check durations.

The Grafana dashboard visualizes:
- Total checks
- Successful and failed checks
- Check execution rate
- Average check duration
- Total failed checks

## Running Locally

### Prerequisites

- Go 1.26+
- Docker Desktop
- Docker Compose

### 1. Clone the repository

```bash
git clone https://github.com/AdemGhalleb/ItWorksOnMyCluster.git
cd ItWorksOnMyCluster
```

### 2. Configure environment variables

Create a `.env` file:

```env
DB_USER=crashloop
DB_PASSWORD=development
DB_NAME=crashloop
DB_PORT=5432
```

### 3. Start the application

```bash
docker compose up -d --build
```

Check the running containers:

```bash
docker compose ps
```

## Kubernetes Deployment

The Kubernetes deployment uses a local kind cluster.

### 1. Create the cluster

```bash
kind create cluster --name crashloop-cluster
```

### 2. Build and load application images

Build the API and worker images, then load them into kind:

```bash
docker build --build-arg APP=api -t crashloop-api:v1 .
docker build --build-arg APP=worker -t crashloop-worker:v2 .

kind load docker-image crashloop-api:v1 --name crashloop-cluster
kind load docker-image crashloop-worker:v2 --name crashloop-cluster
```

### 3. Create Kubernetes configuration

Apply the namespace and ConfigMap:

```bash
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/config.yaml
```

Create the database Secret:

```bash
kubectl create secret generic crashloop-db \
  --namespace crashloop \
  --from-literal=DB_PASSWORD=development \
  --from-literal=POSTGRES_PASSWORD=development
```

Create the database schema ConfigMap:

```bash
kubectl create configmap crashloop-schema \
  --namespace crashloop \
  --from-file=001_create_monitoring_tables.sql=migrations/001_create_monitoring_tables.sql
```

### 4. Deploy the application

```bash
kubectl apply -f k8s/postgres.yaml
kubectl rollout status statefulset/postgres -n crashloop

kubectl apply -f k8s/app.yaml
kubectl apply -f k8s/worker-metrics.yaml

kubectl rollout status deployment/api -n crashloop
kubectl rollout status deployment/worker -n crashloop
```

### 5. Deploy the monitoring stack

```bash
kubectl apply -f k8s/prometheus.yaml
kubectl apply -f k8s/grafana.yaml
```

Verify the resources:

```bash
kubectl get pods -n crashloop
kubectl get services -n crashloop
kubectl get pvc -n crashloop
```

## Accessing the Services

Use Kubernetes port forwarding to access the services locally.

| Service | Port-forward command | Local URL |
|---|---|---|
| API | `kubectl port-forward -n crashloop service/api 8080:8080` | http://localhost:8080 |
| Prometheus | `kubectl port-forward -n crashloop service/prometheus 9091:9090` | http://localhost:9091 |
| Grafana | `kubectl port-forward -n crashloop service/grafana 3000:3000` | http://localhost:3000 |

Grafana's initial development credentials:

- Username: `admin`
- Password: `admin`

## Project Structure

```text
ItWorksOnMyCluster/
├── cmd/
│   ├── api/
│   └── worker/
├── internal/
│   ├── config/
│   ├── database/
│   ├── handler/
│   └── monitor/
│       ├── checker.go
│       ├── metrics.go
│       ├── repository.go
│       ├── scheduler.go
│       └── worker.go
├── migrations/
├── k8s/
├── monitoring/
│   └── grafana/
├── Dockerfile
├── compose.yaml
├── go.mod
└── README.md
```

## Learning Objectives

This project was built to gain practical experience with:

- Building backend services in Go.
- Managing concurrency and background workers.
- Containerizing applications using multi-stage Docker builds.
- Orchestrating workloads with Kubernetes.
- Managing application configuration and secrets.
- Working with persistent volumes and StatefulSets.
- Implementing application observability with Prometheus and Grafana.

## Future Improvements

- Kubernetes resource requests and limits.
- Persistent storage for Prometheus and Grafana.
- Automated deployment through CI/CD.
- Kubernetes Ingress and external access.
- Additional application-level metrics and alerting.

---

**Built as a hands-on exploration of Go backend engineering, Docker, Kubernetes, and cloud-native observability.**