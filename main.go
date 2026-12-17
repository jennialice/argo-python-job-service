package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	workflowv1 "github.com/argoproj/argo-workflows/v3/pkg/apis/workflow/v1alpha1"
	wfclientset "github.com/argoproj/argo-workflows/v3/pkg/client/clientset/versioned"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/yaml"
)

type Server struct {
	argoClient *wfclientset.Clientset
	namespace  string
}

type CreateRequest struct {
	Workflow   string            `json:"workflow"`
	Parameters map[string]string `json:"parameters"`
}

func main() {
	namespace := "argo"
	workflowDir := "workflows"

	// Load Kubernetes configuration.
	config, err := rest.InClusterConfig()
	if err != nil {
		kubeconfig := filepath.Join(os.Getenv("HOME"), ".kube", "config")
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			log.Fatalf("Could not load Kubernetes config: %v", err)
		}
	}

	// Create Argo client.
	argoClient, err := wfclientset.NewForConfig(config)
	if err != nil {
		log.Fatalf("Could not create Argo client: %v", err)
	}

	server := &Server{
		argoClient: argoClient,
		namespace:  namespace,
	}

	http.HandleFunc("GET /healthz", server.healthHandler)
	http.HandleFunc("POST /jobs", server.createJobHandler)
	http.HandleFunc("GET /jobs/{id}", server.getJobHandler)
	http.HandleFunc("DELETE /jobs/{id}", server.deleteJobHandler)

	log.Printf("Starting server on :8080")
	log.Printf("Workflow directory: %s", workflowDir)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

func (s *Server) createJobHandler(w http.ResponseWriter, r *http.Request) {
	var request CreateRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.Workflow == "" {
		http.Error(w, "Workflow filename is required", http.StatusBadRequest)
		return
	}

	// Prevent callers from accessing files outside workflows/.
	if filepath.Base(request.Workflow) != request.Workflow {
		http.Error(w, "Only workflow filenames are allowed", http.StatusBadRequest)
		return
	}

	workflowPath := filepath.Join("workflows", request.Workflow)

	// Read YAML file.
	data, err := os.ReadFile(workflowPath)
	if err != nil {
		http.Error(w, "Could not read workflow file", http.StatusNotFound)
		return
	}

	// Parse YAML into an Argo Workflow.
	var workflow workflowv1.Workflow

	if err := yaml.Unmarshal(data, &workflow); err != nil {
		http.Error(w, "Invalid workflow YAML: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Apply supplied parameters to the workflow arguments.
	for i := range workflow.Spec.Arguments.Parameters {
		parameter := &workflow.Spec.Arguments.Parameters[i]

		if value, ok := request.Parameters[parameter.Name]; ok {
			parameter.Value = workflowv1.AnyStringPtr(value)
		}
	}

	// Set namespace and generated name.
	workflow.Namespace = s.namespace
	workflow.Name = ""
	workflow.GenerateName = "workflow-"
	workflow.Status = workflowv1.WorkflowStatus{}

	// Submit workflow to Argo.
	created, err := s.argoClient.
		ArgoprojV1alpha1().
		Workflows(s.namespace).
		Create(r.Context(), &workflow, metav1.CreateOptions{})

	if err != nil {
		log.Printf("Workflow submission failed: %v", err)
		http.Error(w, "Could not submit workflow", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"id":     created.Name,
		"status": string(created.Status.Phase),
	})
}

func (s *Server) getJobHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	workflow, err := s.argoClient.
		ArgoprojV1alpha1().
		Workflows(s.namespace).
		Get(r.Context(), id, metav1.GetOptions{})

	if err != nil {
		http.Error(w, "Workflow not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(workflow)
}

func (s *Server) deleteJobHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := s.argoClient.
		ArgoprojV1alpha1().
		Workflows(s.namespace).
		Delete(r.Context(), id, metav1.DeleteOptions{})

	if err != nil {
		http.Error(w, "Could not delete workflow", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
