# Deployment Guide

This guide covers deployment strategies for the Imperial Fleet API across different environments and platforms.

## Table of Contents

- [Environment Setup](#environment-setup)
- [Docker Deployment](#docker-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Cloud Deployment](#cloud-deployment)
- [CI/CD Pipeline](#cicd-pipeline)
- [Monitoring Setup](#monitoring-setup)
- [Security Considerations](#security-considerations)
- [Troubleshooting](#troubleshooting)

## Environment Setup

### Development Environment

The development environment is designed for local development with hot reload and debugging capabilities.

```bash
# Clone repository
git clone https://github.com/imperial-fleet/api.git
cd imperial-fleet-api

# Setup development environment
make setup

# Start development services
make docker-dev
```

**Development Services:**
- API Server: http://localhost:8081
- PostgreSQL: localhost:5433
- Redis: localhost:6380
- Adminer (DB Admin): http://localhost:8082
- Redis Commander: http://localhost:8083
- Mailhog (Email Testing): http://localhost:8025

### Staging Environment

The staging environment mirrors production for testing and validation.

```bash
# Configure staging environment
cp .env.example .env.staging
# Edit .env.staging with staging-specific values

# Deploy to staging
docker-compose -f docker-compose.yml --env-file .env.staging up -d
```

### Production Environment

Production deployment with full observability and security features.

```bash
# Configure production environment
cp .env.example .env.production
# Edit .env.production with production values

# Generate SSL certificates
make ssl-generate

# Deploy to production
make prod-deploy
```

## Docker Deployment

### Single Server Deployment

For small to medium deployments on a single server:

```bash
# Build and deploy
docker-compose up -d

# Verify deployment
docker-compose ps
docker-compose logs api
```

### Multi-Server Deployment

For larger deployments across multiple servers:

```bash
# Deploy database server
docker-compose -f docker-compose.db.yml up -d

# Deploy application servers
docker-compose -f docker-compose.app.yml up -d

# Deploy monitoring stack
docker-compose -f docker-compose.monitoring.yml up -d
```

### Docker Swarm Deployment

For orchestrated deployment with Docker Swarm:

```bash
# Initialize swarm
docker swarm init

# Deploy stack
docker stack deploy -c docker-compose.swarm.yml imperial-fleet

# Scale services
docker service scale imperial-fleet_api=3
```

## Kubernetes Deployment

### Prerequisites

- Kubernetes cluster (1.20+)
- kubectl configured
- Helm 3.x (optional)

### Basic Deployment

```bash
# Create namespace
kubectl create namespace imperial-fleet

# Apply configurations
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secrets.yaml
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/redis.yaml
kubectl apply -f k8s/api.yaml
kubectl apply -f k8s/ingress.yaml

# Verify deployment
kubectl get pods -n imperial-fleet
kubectl get services -n imperial-fleet
```

### Helm Deployment

```bash
# Add Helm repository
helm repo add imperial-fleet https://charts.imperial-fleet.com

# Install with Helm
helm install imperial-fleet imperial-fleet/api \
  --namespace imperial-fleet \
  --create-namespace \
  --values values.production.yaml
```

### Scaling and Updates

```bash
# Scale deployment
kubectl scale deployment api --replicas=5 -n imperial-fleet

# Rolling update
kubectl set image deployment/api api=imperial-fleet-api:v2.0.0 -n imperial-fleet

# Check rollout status
kubectl rollout status deployment/api -n imperial-fleet
```

## Cloud Deployment

### AWS Deployment

#### ECS Deployment

```bash
# Create ECS cluster
aws ecs create-cluster --cluster-name imperial-fleet

# Register task definition
aws ecs register-task-definition --cli-input-json file://ecs-task-definition.json

# Create service
aws ecs create-service \
  --cluster imperial-fleet \
  --service-name api \
  --task-definition imperial-fleet-api:1 \
  --desired-count 2
```

#### EKS Deployment

```bash
# Create EKS cluster
eksctl create cluster --name imperial-fleet --region us-west-2

# Deploy application
kubectl apply -f k8s/
```

### Google Cloud Deployment

#### Cloud Run Deployment

```bash
# Build and push image
gcloud builds submit --tag gcr.io/PROJECT_ID/imperial-fleet-api

# Deploy to Cloud Run
gcloud run deploy imperial-fleet-api \
  --image gcr.io/PROJECT_ID/imperial-fleet-api \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

#### GKE Deployment

```bash
# Create GKE cluster
gcloud container clusters create imperial-fleet \
  --zone us-central1-a \
  --num-nodes 3

# Deploy application
kubectl apply -f k8s/
```

### Azure Deployment

#### Container Instances

```bash
# Create resource group
az group create --name imperial-fleet --location eastus

# Deploy container
az container create \
  --resource-group imperial-fleet \
  --name imperial-fleet-api \
  --image imperial-fleet-api:latest \
  --ports 8080
```

#### AKS Deployment

```bash
# Create AKS cluster
az aks create \
  --resource-group imperial-fleet \
  --name imperial-fleet-cluster \
  --node-count 3

# Get credentials
az aks get-credentials --resource-group imperial-fleet --name imperial-fleet-cluster

# Deploy application
kubectl apply -f k8s/
```

## CI/CD Pipeline

### GitHub Actions

The project includes a comprehensive GitHub Actions workflow:

```yaml
# .github/workflows/ci-cd.yml
name: CI/CD Pipeline

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v3
        with:
          go-version: 1.24
      - run: make test
      - run: make lint
      - run: make security-scan

  build:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: docker/build-push-action@v3
        with:
          push: true
          tags: imperial-fleet-api:${{ github.sha }}

  deploy:
    needs: build
    runs-on: ubuntu-latest
    if: github.ref == 'refs/heads/main'
    steps:
      - name: Deploy to production
        run: |
          # Deployment commands
```

### GitLab CI

```yaml
# .gitlab-ci.yml
stages:
  - test
  - build
  - deploy

test:
  stage: test
  script:
    - make test
    - make lint

build:
  stage: build
  script:
    - docker build -t $CI_REGISTRY_IMAGE:$CI_COMMIT_SHA .
    - docker push $CI_REGISTRY_IMAGE:$CI_COMMIT_SHA

deploy:
  stage: deploy
  script:
    - kubectl set image deployment/api api=$CI_REGISTRY_IMAGE:$CI_COMMIT_SHA
  only:
    - main
```

### Jenkins Pipeline

```groovy
pipeline {
    agent any
    
    stages {
        stage('Test') {
            steps {
                sh 'make test'
                sh 'make lint'
            }
        }
        
        stage('Build') {
            steps {
                sh 'docker build -t imperial-fleet-api:${BUILD_NUMBER} .'
            }
        }
        
        stage('Deploy') {
            when {
                branch 'main'
            }
            steps {
                sh 'kubectl set image deployment/api api=imperial-fleet-api:${BUILD_NUMBER}'
            }
        }
    }
}
```

## Monitoring Setup

### Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'imperial-fleet-api'
    static_configs:
      - targets: ['api:8080']
    metrics_path: '/metrics'
```

### Grafana Dashboards

Import the provided dashboards:

1. **Application Overview**: `monitoring/grafana/dashboards/app-overview.json`
2. **Database Metrics**: `monitoring/grafana/dashboards/database.json`
3. **HTTP Metrics**: `monitoring/grafana/dashboards/http.json`
4. **Business Metrics**: `monitoring/grafana/dashboards/business.json`

### Alerting Rules

```yaml
# alerts.yml
groups:
  - name: imperial-fleet-api
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status_code=~"5.."}[5m]) > 0.1
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: High error rate detected
```

## Security Considerations

### SSL/TLS Configuration

```bash
# Generate production certificates
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout nginx/ssl/key.pem \
  -out nginx/ssl/cert.pem \
  -subj "/C=US/ST=Galaxy/L=DeathStar/O=Imperial Fleet/CN=api.imperial-fleet.com"
```

### Secrets Management

#### Kubernetes Secrets

```bash
# Create secrets
kubectl create secret generic api-secrets \
  --from-literal=jwt-secret=your-jwt-secret \
  --from-literal=db-password=your-db-password \
  --namespace imperial-fleet
```

#### Docker Secrets

```bash
# Create Docker secrets
echo "your-jwt-secret" | docker secret create jwt_secret -
echo "your-db-password" | docker secret create db_password -
```

### Network Security

```yaml
# Network policies for Kubernetes
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: api-network-policy
spec:
  podSelector:
    matchLabels:
      app: api
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: nginx
    ports:
    - protocol: TCP
      port: 8080
```

## Troubleshooting

### Common Issues

#### Database Connection Issues

```bash
# Check database connectivity
kubectl exec -it postgres-pod -- pg_isready -U imperial_user

# Check database logs
kubectl logs postgres-pod

# Test connection from API pod
kubectl exec -it api-pod -- nc -zv postgres 5432
```

#### Memory Issues

```bash
# Check memory usage
kubectl top pods

# Increase memory limits
kubectl patch deployment api -p '{"spec":{"template":{"spec":{"containers":[{"name":"api","resources":{"limits":{"memory":"1Gi"}}}]}}}}'
```

#### Performance Issues

```bash
# Check metrics
curl http://localhost:9090/api/v1/query?query=http_request_duration_seconds

# Scale deployment
kubectl scale deployment api --replicas=5
```

### Debugging Commands

```bash
# View application logs
kubectl logs -f deployment/api

# Execute commands in pod
kubectl exec -it api-pod -- /bin/sh

# Port forward for debugging
kubectl port-forward service/api 8080:8080

# Describe resources
kubectl describe pod api-pod
kubectl describe service api
```

### Health Check Verification

```bash
# Check health endpoints
curl -k https://localhost/health
curl -k https://localhost/ready
curl -k https://localhost/live

# Check metrics endpoint
curl -k https://localhost/metrics
```

## Backup and Recovery

### Database Backup

```bash
# Create backup
kubectl exec postgres-pod -- pg_dump -U imperial_user imperial_fleet > backup.sql

# Restore backup
kubectl exec -i postgres-pod -- psql -U imperial_user imperial_fleet < backup.sql
```

### Configuration Backup

```bash
# Backup Kubernetes configurations
kubectl get all -o yaml > k8s-backup.yaml

# Backup secrets
kubectl get secrets -o yaml > secrets-backup.yaml
```

## Performance Tuning

### Database Optimization

```sql
-- Create indexes for better performance
CREATE INDEX CONCURRENTLY idx_spaceships_status ON spaceships(status);
CREATE INDEX CONCURRENTLY idx_spaceships_class ON spaceships(class);
CREATE INDEX CONCURRENTLY idx_users_rank ON users(rank);
```

### Application Tuning

```yaml
# Kubernetes resource limits
resources:
  requests:
    memory: "256Mi"
    cpu: "250m"
  limits:
    memory: "512Mi"
    cpu: "500m"
```

### Cache Configuration

```yaml
# Redis configuration
redis:
  maxmemory: 256mb
  maxmemory-policy: allkeys-lru
  timeout: 300
```

This deployment guide provides comprehensive instructions for deploying the Imperial Fleet API across various environments and platforms. Follow the appropriate section based on your deployment requirements and infrastructure setup.

