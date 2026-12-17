
# Argo Workflow Service

A small Go REST API for submitting Argo Workflows using YAML definitions.

The service reads workflow definitions from the local `workflows/` directory, applies parameters provided in a POST request, and submits the workflow to Argo Workflows.

The service is workflow-agnostic, meaning it can submit different types of workflows without changing the Go code.

## Project structure

```text
argo-workflow-service/
├── main.go
├── go.mod
├── go.sum
├── README.md
└── workflows/
    ├── python-concat.yaml
    ├── shell-command.yaml
    └── multi-step.yaml
```

## Requirements

- Go
- Docker Desktop (for local Kubernetes)
- Kubernetes cluster
- Argo Workflows installed in the cluster
- Access to the cluster through a Kubernetes configuration file

This project was developed and tested on macOS using Docker Desktop Kubernetes.

It should also work on Windows and Linux, provided Go, Kubernetes and Argo Workflows are properly installed.

## About Argo Workflows

This service uses [Argo Workflows](https://argoproj.github.io/workflows/) to execute workflows on Kubernetes.

Argo Workflows is an open-source workflow engine for Kubernetes. It allows you to define and execute container-based workflows using YAML files.

A workflow can consist of a single task or multiple steps and can run different types of workloads, such as Python scripts, shell commands, and data processing jobs.

In this project, Argo is responsible for executing the workflows, while the Go service provides a REST API to submit them.

### Argo Workflows documentation

- [Official documentation](https://argo-workflows.readthedocs.io/)
- [Getting started](https://argo-workflows.readthedocs.io/en/latest/quick-start/)
- [Workflow concepts](https://argo-workflows.readthedocs.io/en/latest/workflow-concepts/)
- [Workflow examples](https://github.com/argoproj/argo-workflows/tree/main/examples)
- [Installation guide](https://argo-workflows.readthedocs.io/en/latest/installation/)

## Before running the service

A Kubernetes cluster must be running before starting the application.

For local development, Docker Desktop can be used with Kubernetes enabled.

Make sure:

1. Docker Desktop is running.
2. Kubernetes is enabled in Docker Desktop.
3. Your Kubernetes context points to the correct cluster.
4. Argo Workflows is installed in the cluster.

Check that Kubernetes is running:

```bash
kubectl cluster-info
```

Check that Argo Workflows is running:

```bash
kubectl get pods -n argo
```

## Getting started

Clone the repository:

```bash
git clone https://github.com/jennialice/argo-workflow-service.git
cd argo-workflow-service
```

Install dependencies:

```bash
go mod tidy
```

Make sure your Kubernetes configuration is available. The application uses the default kubeconfig location unless the `KUBECONFIG` environment variable is set.

Start the service:

```bash
go run main.go
```

The API will be available at:

```text
http://localhost:8080
```

## Submitting a workflow

Send a POST request to `/jobs` with the workflow filename and its parameters.

Example:

```bash
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "workflow": "python-concat.yaml",
    "parameters": {
      "string1": "Hello ",
      "string2": "World!"
    }
  }'
```

The service reads `python-concat.yaml` from the `workflows/` directory, applies the supplied parameters, and submits the workflow to Argo.

The response contains the generated workflow ID:

```json
{
  "id": "workflow-xxxxx",
  "status": ""
}
```

## API endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/healthz` | Check if the API is running |
| POST | `/jobs` | Submit a workflow |
| GET | `/jobs/{id}` | Get workflow details |
| DELETE | `/jobs/{id}` | Delete a workflow |

## Checking workflow execution

List workflows:

```bash
kubectl get workflows -n argo
```

Check the pods:

```bash
kubectl get pods -n argo
```

Check workflow logs:

```bash
kubectl logs -n argo <pod-name> -c main
```

Get workflow details through the API:

```bash
curl http://localhost:8080/jobs/<workflow-id>
```

Delete a workflow:

```bash
curl -X DELETE http://localhost:8080/jobs/<workflow-id>
```

## Workflow definitions

Workflow definitions are stored in the `workflows/` directory.

Each file contains a complete Argo Workflow definition, including the templates and parameters required for execution.

The Go service does not contain any workflow-specific logic. The actual execution logic stays in the workflow definition.

To add a new workflow, simply add another YAML file to the directory and submit it through the API.

## Configuration

| Setting | Default |
|---|---|
| Port | `8080` |
| Workflow directory | `workflows` |
| Kubernetes namespace | `argo` |
| Kubeconfig | `~/.kube/config` (macOS/Linux) or `%USERPROFILE%\.kube\config` (Windows) |

## Notes

- The service uses the official Argo Workflows Go client.
- Workflow files must be available locally to the Go service.
- The Kubernetes identity used by the service needs permission to create, retrieve, and delete workflows.
- Only use trusted workflow definitions. Workflows can execute containers and commands in your Kubernetes cluster.
