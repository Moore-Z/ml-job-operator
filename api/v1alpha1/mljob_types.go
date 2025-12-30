/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// MLJobSpec defines the desired state of MLJob
type MLJobSpec struct {
	// Image is the Docker image for the training workload
    // +kubebuilder:validation:Required
    Image string `json:"image"`

    // Replicas is the number of distributed training workers
    // +kubebuilder:validation:Minimum=1
    // +kubebuilder:default=1
    Replicas *int32 `json:"replicas,omitempty"`

    // GpuCount is the number of GPUs per worker pod
    // +kubebuilder:validation:Minimum=0
    // +kubebuilder:default=1
    GpuCount *int32 `json:"gpuCount,omitempty"`

    // Command to execute in the container (overrides ENTRYPOINT)
    Command []string `json:"command,omitempty"`

    // Args to pass to the command
    Args []string `json:"args,omitempty"`

    // RestartPolicy defines the restart behavior for failed workers
    // +kubebuilder:validation:Enum=Never;OnFailure;Always
    // +kubebuilder:default=OnFailure
    RestartPolicy string `json:"restartPolicy,omitempty"`

    // SchedulingPolicy defines GPU scheduling strategy
    // +kubebuilder:validation:Enum=BestFit;FirstFit;Spread
    // +kubebuilder:default=BestFit
    SchedulingPolicy string `json:"schedulingPolicy,omitempty"`

    // PyTorchConfig contains PyTorch DDP/FSDP specific configuration
    PyTorchConfig *PyTorchConfig `json:"pytorchConfig,omitempty"`

    // ResourceLimits defines resource requests/limits per worker
    ResourceLimits *ResourceLimits `json:"resourceLimits,omitempty"`
}

// PyTorchConfig defines PyTorch distributed training configuration
type PyTorchConfig struct {
    // Backend for distributed communication (gloo, nccl, mpi)
    // +kubebuilder:validation:Enum=gloo;nccl;mpi
    // +kubebuilder:default=nccl
    Backend string `json:"backend,omitempty"`

    // MasterPort is the port for rank 0 process
    // +kubebuilder:validation:Minimum=1024
    // +kubebuilder:validation:Maximum=65535
    // +kubebuilder:default=29500
    MasterPort *int32 `json:"masterPort,omitempty"`

    // EnableRDMA for high-performance RDMA networking
    EnableRDMA bool `json:"enableRdma,omitempty"`
}

// ResourceLimits defines compute resource limits
type ResourceLimits struct {
    // CPU request (e.g., "2", "2000m")
    CPU string `json:"cpu,omitempty"`

    // Memory request (e.g., "4Gi", "8192Mi")
    Memory string `json:"memory,omitempty"`

    // CPULimit is the CPU limit
    CPULimit string `json:"cpuLimit,omitempty"`

    // MemoryLimit is the memory limit
    MemoryLimit string `json:"memoryLimit,omitempty"`
}

// MLJobStatus defines the observed state of MLJob.
type MLJobStatus struct {
    // Phase represents the current lifecycle phase
    // +kubebuilder:validation:Enum=Pending;Scheduling;Running;Succeeded;Failed
    Phase string `json:"phase,omitempty"`

    // Active is the number of actively running pods
    Active int32 `json:"active,omitempty"`

    // Succeeded is the number of pods which reached phase Succeeded
    Succeeded int32 `json:"succeeded,omitempty"`

    // Failed is the number of pods which reached phase Failed
    Failed int32 `json:"failed,omitempty"`

    // StartTime is when the job started running
    StartTime *metav1.Time `json:"startTime,omitempty"`

    // CompletionTime is when the job completed
    CompletionTime *metav1.Time `json:"completionTime,omitempty"`

    // Conditions track the job's state transitions
    Conditions []metav1.Condition `json:"conditions,omitempty"`

    // WorkerStatuses tracks individual worker pod states
    WorkerStatuses []WorkerStatus `json:"workerStatuses,omitempty"`
}

// WorkerStatus tracks an individual worker's state
type WorkerStatus struct {
    // Rank is the worker's rank in the distributed job
    Rank int32 `json:"rank"`

    // PodName is the name of the worker pod
    PodName string `json:"podName"`

    // Phase is the worker's current phase
    Phase string `json:"phase"`

    // NodeName is the node the worker is scheduled on
    NodeName string `json:"nodeName,omitempty"`

    // GPUsAllocated is the number of GPUs allocated to this worker
    GPUsAllocated int32 `json:"gpusAllocated,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.spec.replicas`
// +kubebuilder:printcolumn:name="GPUs",type=integer,JSONPath=`.spec.gpuCount`
// +kubebuilder:printcolumn:name="Active",type=integer,JSONPath=`.status.active`
// +kubebuilder:printcolumn:name="Image",type=string,JSONPath=`.spec.image`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// MLJob is the Schema for the mljobs API
type MLJob struct {
	metav1.TypeMeta   `json:",inline"`
    metav1.ObjectMeta `json:"metadata,omitempty"`

    Spec   MLJobSpec   `json:"spec,omitempty"`
    Status MLJobStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MLJobList contains a list of MLJob
type MLJobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []MLJob `json:"items"`
}

func init() {
	SchemeBuilder.Register(&MLJob{}, &MLJobList{})
}
