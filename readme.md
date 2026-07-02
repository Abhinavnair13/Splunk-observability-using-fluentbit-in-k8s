# Kubernetes Telemetry & Microservices Pipeline

A fully localized Kubernetes distributed system demonstrating message brokering, stateful data storage, and an end-to-end observability pipeline using Splunk and Fluent Bit.

## Architecture

This project consists of two Go microservices (Producer and Consumer) communicating via RabbitMQ, persisting data to PostgreSQL, and routing logs to Splunk via a Fluent Bit DaemonSet.

## Prerequisites

Ensure you have the following installed on your machine:
- **Docker:** Container engine
- **Minikube:** Local Kubernetes cluster
- **kubectl:** Kubernetes command-line tool
- **Helm:** Kubernetes package manager

## Directory Structure

```text
.
├── consumer/            # Go Consumer microservice source code & Dockerfile
├── producer/            # Go Producer microservice source code & Dockerfile
├── deployments/
│   ├── go-apps/         # Helm chart for the Go Producer and Consumer
│   ├── infrastructure/  # StatefulSet and Deployment YAMLs for Postgres & RabbitMQ
│   └── observability/   # Helm charts and configurations for Splunk & Fluent Bit
```

## Quick Start Guide

### 1. Start the Cluster

Spin up your local Kubernetes cluster using Minikube:

```bash
minikube start
```

### 2. Deploy Foundation Infrastructure

Deploy the stateful data layers (PostgreSQL and RabbitMQ) using native Kubernetes manifests:

```bash
kubectl apply -f deployments/infrastructure/postgres/postgres.yaml
kubectl apply -f deployments/infrastructure/rabbitmq/rabbitmq.yaml
```

Wait for both pods to reach the Running state before proceeding:

```bash
kubectl get pods -w
```

### 3. Deploy the Observability Stack

Deploy Splunk using the local Helm chart, then add the official Fluent Bit repository and deploy the telemetry DaemonSet.

> [!NOTE]
> Ensure the Splunk HTTP Event Collector (HEC) token in `deployments/observability/fluentbit/values.yaml` matches the one configured in your Splunk instance.

```bash
# Install Splunk
helm install splunk ./deployments/observability/splunk

# Install Fluent Bit
helm repo add fluent https://fluent.github.io/helm-charts
helm repo update
helm install fluent-bit fluent/fluent-bit -f deployments/observability/fluentbit/values.yaml
```

### 4. Build Application Images

Because Minikube runs in an isolated environment, you must build the Go microservice Docker images directly into Minikube's internal registry.

Link your terminal to Minikube's Docker daemon and build the images:

```bash
eval $(minikube docker-env)

# Build the Producer
cd producer
docker build -t my-go-producer:latest .
cd ..

# Build the Consumer
cd consumer
docker build -t my-go-consumer:latest .
cd ..
```

### 5. Deploy the Microservices

Now that the images are built and the infrastructure is ready, deploy the Go backend apps using their Helm chart:

```bash
helm install my-backend-apps ./deployments/go-apps
```

### 6. Verify and Access

Check that all pods are running successfully:

```bash
kubectl get pods
```

To view the live telemetry data flowing through the system, port-forward the Splunk UI to your local machine:

```bash
kubectl port-forward svc/splunk-service 8000:8000
```

Open your browser and navigate to `http://localhost:8000`. Log in with your username =`admin` and passwords as configured in `deployments/observability/splunk/values.yaml` `password` field and search for `index="main"` to see the data stream.