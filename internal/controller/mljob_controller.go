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

package controller

import (
	"context"
	"fmt"
	"sort"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	trainingv1alpha1 "github.com/Moore-Z/ml-job-operator/api/v1alpha1"
)

const (
	jobOwnerKey = ".metadata.controller"
	finalizerName = "training.example.com/finalizer"
)

// MLJobReconciler reconciles a MLJob object
type MLJobReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=training.example.com,resources=mljobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=training.example.com,resources=mljobs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=training.example.com,resources=mljobs/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=nodes,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete

// Reconcile implements the reconciliation loop for MLJob resources
func (r *MLJobReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the MLJob instance
	mljob := &trainingv1alpha1.MLJob{}
	if err := r.Get(ctx, req.NamespacedName, mljob); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get MLJob")
		return ctrl.Result{}, err
	}

	// Handle deletion with finalizer
	if !mljob.ObjectMeta.DeletionTimestamp.IsZero() {
		if controllerutil.ContainsFinalizer(mljob, finalizerName) {
			if err := r.cleanupResources(ctx, mljob); err != nil {
				return ctrl.Result{}, err
			}
			controllerutil.RemoveFinalizer(mljob, finalizerName)
			if err := r.Update(ctx, mljob); err != nil {
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(mljob, finalizerName) {
		controllerutil.AddFinalizer(mljob, finalizerName)
		if err := r.Update(ctx, mljob); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Initialize status if empty
	if mljob.Status.Phase == "" {
		mljob.Status.Phase = "Pending"
		if err := r.Status().Update(ctx, mljob); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Reconcile Service for distributed training
	if err := r.reconcileService(ctx, mljob); err != nil {
		log.Error(err, "Failed to reconcile Service")
		return ctrl.Result{}, err
	}

	// Reconcile StatefulSet with GPU scheduling
	if err := r.reconcileStatefulSet(ctx, mljob); err != nil {
		log.Error(err, "Failed to reconcile StatefulSet")
		return ctrl.Result{}, err
	}

	// Update status based on StatefulSet and Pods
	if err := r.updateStatus(ctx, mljob); err != nil {
		log.Error(err, "Failed to update status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
}

// reconcileService creates a headless service for distributed training
func (r *MLJobReconciler) reconcileService(ctx context.Context, mljob *trainingv1alpha1.MLJob) error {
	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      mljob.Name + "-svc",
			Namespace: mljob.Namespace,
		},
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
		// Set MLJob as owner
		if err := controllerutil.SetControllerReference(mljob, service, r.Scheme); err != nil {
			return err
		}

		// Configure headless service for StatefulSet
		service.Spec = corev1.ServiceSpec{
			ClusterIP: "None",
			Selector: map[string]string{
				"app":        mljob.Name,
				"controller": "mljob",
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "master-port",
					Port:       r.getMasterPort(mljob),
					TargetPort: intstr.FromInt(int(r.getMasterPort(mljob))),
					Protocol:   corev1.ProtocolTCP,
				},
				{
					Name:       "grpc",
					Port:       50051,
					TargetPort: intstr.FromInt(50051),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		}
		return nil
	})

	return err
}

// reconcileStatefulSet creates or updates the StatefulSet for training workers
func (r *MLJobReconciler) reconcileStatefulSet(ctx context.Context, mljob *trainingv1alpha1.MLJob) error {
	log := logf.FromContext(ctx)

	replicas := int32(1)
	if mljob.Spec.Replicas != nil {
		replicas = *mljob.Spec.Replicas
	}

	gpuCount := int32(1)
	if mljob.Spec.GpuCount != nil {
		gpuCount = *mljob.Spec.GpuCount
	}

	// Update phase to Scheduling when creating pods
	if mljob.Status.Phase == "Pending" {
		mljob.Status.Phase = "Scheduling"
		if err := r.Status().Update(ctx, mljob); err != nil {
			return err
		}
	}

	// Get available nodes with GPU capacity for bin-packing
	nodes, err := r.getNodesWithGPUs(ctx)
	if err != nil {
		log.Error(err, "Failed to list nodes")
		return err
	}

	// Apply bin-packing scheduling policy
	schedulingPolicy := "BestFit"
	if mljob.Spec.SchedulingPolicy != "" {
		schedulingPolicy = mljob.Spec.SchedulingPolicy
	}

	nodeSelector, nodeAffinity := r.scheduleGPUs(nodes, gpuCount, int(replicas), schedulingPolicy)

	sts := &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      mljob.Name,
			Namespace: mljob.Namespace,
		},
	}

	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, sts, func() error {
		if err := controllerutil.SetControllerReference(mljob, sts, r.Scheme); err != nil {
			return err
		}

		sts.Spec = appsv1.StatefulSetSpec{
			Replicas:    &replicas,
			ServiceName: mljob.Name + "-svc",
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app":        mljob.Name,
					"controller": "mljob",
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"app":        mljob.Name,
						"controller": "mljob",
					},
				},
				Spec: corev1.PodSpec{
					NodeSelector: nodeSelector,
					Affinity:     nodeAffinity,
					RestartPolicy: r.getRestartPolicy(mljob),
					Containers: []corev1.Container{
						{
							Name:    "worker",
							Image:   mljob.Spec.Image,
							Command: mljob.Spec.Command,
							Args:    mljob.Spec.Args,
							Env:     r.buildEnvVars(mljob, replicas),
							Resources: r.buildResourceRequirements(mljob, gpuCount),
							Ports: []corev1.ContainerPort{
								{
									Name:          "master-port",
									ContainerPort: r.getMasterPort(mljob),
								},
								{
									Name:          "grpc",
									ContainerPort: 50051,
								},
							},
						},
					},
				},
			},
		}
		return nil
	})

	return err
}

// getNodesWithGPUs retrieves cluster nodes with GPU capacity
func (r *MLJobReconciler) getNodesWithGPUs(ctx context.Context) ([]corev1.Node, error) {
	nodeList := &corev1.NodeList{}
	if err := r.List(ctx, nodeList); err != nil {
		return nil, err
	}

	var gpuNodes []corev1.Node
	for _, node := range nodeList.Items {
		if _, hasGPU := node.Status.Capacity["nvidia.com/gpu"]; hasGPU {
			gpuNodes = append(gpuNodes, node)
		}
	}
	return gpuNodes, nil
}

// scheduleGPUs implements bin-packing algorithm for GPU allocation
func (r *MLJobReconciler) scheduleGPUs(nodes []corev1.Node, gpuPerPod int32, numPods int, policy string) (map[string]string, *corev1.Affinity) {
	if len(nodes) == 0 {
		return nil, nil
	}

	type nodeGPUInfo struct {
		name         string
		available    int64
		capacity     int64
	}

	var nodeInfos []nodeGPUInfo
	for _, node := range nodes {
		capacity := node.Status.Capacity["nvidia.com/gpu"]
		allocatable := node.Status.Allocatable["nvidia.com/gpu"]

		nodeInfos = append(nodeInfos, nodeGPUInfo{
			name:      node.Name,
			available: allocatable.Value(),
			capacity:  capacity.Value(),
		})
	}

	switch policy {
	case "BestFit":
		// Best-fit: Sort by ascending available GPUs (minimize fragmentation)
		sort.Slice(nodeInfos, func(i, j int) bool {
			if nodeInfos[i].available == nodeInfos[j].available {
				return nodeInfos[i].capacity > nodeInfos[j].capacity
			}
			return nodeInfos[i].available < nodeInfos[j].available
		})
	case "FirstFit":
		// First-fit: Use nodes in original order
	case "Spread":
		// Spread: Sort by descending available GPUs (spread across nodes)
		sort.Slice(nodeInfos, func(i, j int) bool {
			return nodeInfos[i].available > nodeInfos[j].available
		})
	}

	// Build node affinity for preferred scheduling
	var preferredScheduling []corev1.PreferredSchedulingTerm
	for idx, nodeInfo := range nodeInfos {
		if nodeInfo.available >= int64(gpuPerPod) {
			weight := int32(100 - idx*10)
			if weight < 1 {
				weight = 1
			}
			preferredScheduling = append(preferredScheduling, corev1.PreferredSchedulingTerm{
				Weight: weight,
				Preference: corev1.NodeSelectorTerm{
					MatchExpressions: []corev1.NodeSelectorRequirement{
						{
							Key:      "kubernetes.io/hostname",
							Operator: corev1.NodeSelectorOpIn,
							Values:   []string{nodeInfo.name},
						},
					},
				},
			})
		}
	}

	affinity := &corev1.Affinity{
		NodeAffinity: &corev1.NodeAffinity{
			PreferredDuringSchedulingIgnoredDuringExecution: preferredScheduling,
			RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
				NodeSelectorTerms: []corev1.NodeSelectorTerm{
					{
						MatchExpressions: []corev1.NodeSelectorRequirement{
							{
								Key:      "nvidia.com/gpu",
								Operator: corev1.NodeSelectorOpExists,
							},
						},
					},
				},
			},
		},
	}

	return nil, affinity
}

// buildEnvVars creates environment variables for PyTorch DDP
func (r *MLJobReconciler) buildEnvVars(mljob *trainingv1alpha1.MLJob, replicas int32) []corev1.EnvVar {
	backend := "nccl"
	if mljob.Spec.PyTorchConfig != nil && mljob.Spec.PyTorchConfig.Backend != "" {
		backend = mljob.Spec.PyTorchConfig.Backend
	}

	masterAddr := fmt.Sprintf("%s-0.%s-svc.%s.svc.cluster.local", mljob.Name, mljob.Name, mljob.Namespace)
	masterPort := fmt.Sprintf("%d", r.getMasterPort(mljob))

	envVars := []corev1.EnvVar{
		{
			Name:  "WORLD_SIZE",
			Value: fmt.Sprintf("%d", replicas),
		},
		{
			Name: "RANK",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.labels['apps.kubernetes.io/pod-index']",
				},
			},
		},
		{
			Name:  "MASTER_ADDR",
			Value: masterAddr,
		},
		{
			Name:  "MASTER_PORT",
			Value: masterPort,
		},
		{
			Name:  "NCCL_DEBUG",
			Value: "INFO",
		},
		{
			Name:  "TORCH_DISTRIBUTED_BACKEND",
			Value: backend,
		},
		{
			Name: "POD_NAME",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.name",
				},
			},
		},
		{
			Name: "POD_NAMESPACE",
			ValueFrom: &corev1.EnvVarSource{
				FieldRef: &corev1.ObjectFieldSelector{
					FieldPath: "metadata.namespace",
				},
			},
		},
	}

	// Enable RDMA if configured
	if mljob.Spec.PyTorchConfig != nil && mljob.Spec.PyTorchConfig.EnableRDMA {
		envVars = append(envVars, corev1.EnvVar{
			Name:  "NCCL_IB_DISABLE",
			Value: "0",
		})
	}

	return envVars
}

// buildResourceRequirements creates resource requests/limits for GPU pods
func (r *MLJobReconciler) buildResourceRequirements(mljob *trainingv1alpha1.MLJob, gpuCount int32) corev1.ResourceRequirements {
	requests := corev1.ResourceList{
		"nvidia.com/gpu": resource.MustParse(fmt.Sprintf("%d", gpuCount)),
	}
	limits := corev1.ResourceList{
		"nvidia.com/gpu": resource.MustParse(fmt.Sprintf("%d", gpuCount)),
	}

	if mljob.Spec.ResourceLimits != nil {
		if mljob.Spec.ResourceLimits.CPU != "" {
			requests[corev1.ResourceCPU] = resource.MustParse(mljob.Spec.ResourceLimits.CPU)
		}
		if mljob.Spec.ResourceLimits.Memory != "" {
			requests[corev1.ResourceMemory] = resource.MustParse(mljob.Spec.ResourceLimits.Memory)
		}
		if mljob.Spec.ResourceLimits.CPULimit != "" {
			limits[corev1.ResourceCPU] = resource.MustParse(mljob.Spec.ResourceLimits.CPULimit)
		}
		if mljob.Spec.ResourceLimits.MemoryLimit != "" {
			limits[corev1.ResourceMemory] = resource.MustParse(mljob.Spec.ResourceLimits.MemoryLimit)
		}
	}

	return corev1.ResourceRequirements{
		Requests: requests,
		Limits:   limits,
	}
}

// getMasterPort returns the PyTorch master port
func (r *MLJobReconciler) getMasterPort(mljob *trainingv1alpha1.MLJob) int32 {
	if mljob.Spec.PyTorchConfig != nil && mljob.Spec.PyTorchConfig.MasterPort != nil {
		return *mljob.Spec.PyTorchConfig.MasterPort
	}
	return 29500
}

// getRestartPolicy returns the pod restart policy
func (r *MLJobReconciler) getRestartPolicy(mljob *trainingv1alpha1.MLJob) corev1.RestartPolicy {
	switch mljob.Spec.RestartPolicy {
	case "Never":
		return corev1.RestartPolicyNever
	case "Always":
		return corev1.RestartPolicyAlways
	default:
		return corev1.RestartPolicyOnFailure
	}
}

// updateStatus updates MLJob status based on StatefulSet and Pods
func (r *MLJobReconciler) updateStatus(ctx context.Context, mljob *trainingv1alpha1.MLJob) error {
	sts := &appsv1.StatefulSet{}
	err := r.Get(ctx, types.NamespacedName{Name: mljob.Name, Namespace: mljob.Namespace}, sts)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	// List pods owned by this MLJob
	podList := &corev1.PodList{}
	if err := r.List(ctx, podList, client.InNamespace(mljob.Namespace), client.MatchingLabels{
		"app": mljob.Name,
	}); err != nil {
		return err
	}

	// Count pod states
	var active, succeeded, failed int32
	var workerStatuses []trainingv1alpha1.WorkerStatus

	for i, pod := range podList.Items {
		status := trainingv1alpha1.WorkerStatus{
			Rank:     int32(i),
			PodName:  pod.Name,
			Phase:    string(pod.Status.Phase),
			NodeName: pod.Spec.NodeName,
		}

		// Count GPUs allocated
		if gpuReq, ok := pod.Spec.Containers[0].Resources.Requests["nvidia.com/gpu"]; ok {
			status.GPUsAllocated = int32(gpuReq.Value())
		}

		workerStatuses = append(workerStatuses, status)

		switch pod.Status.Phase {
		case corev1.PodRunning:
			active++
		case corev1.PodSucceeded:
			succeeded++
		case corev1.PodFailed:
			failed++
		}
	}

	// Update status
	mljob.Status.Active = active
	mljob.Status.Succeeded = succeeded
	mljob.Status.Failed = failed
	mljob.Status.WorkerStatuses = workerStatuses

	// Update phase
	replicas := int32(1)
	if mljob.Spec.Replicas != nil {
		replicas = *mljob.Spec.Replicas
	}

	if succeeded == replicas {
		mljob.Status.Phase = "Succeeded"
		now := metav1.Now()
		mljob.Status.CompletionTime = &now
		r.setCondition(mljob, "Completed", metav1.ConditionTrue, "JobSucceeded", "All workers completed successfully")
	} else if failed > 0 {
		mljob.Status.Phase = "Failed"
		now := metav1.Now()
		mljob.Status.CompletionTime = &now
		r.setCondition(mljob, "Failed", metav1.ConditionTrue, "WorkerFailed", fmt.Sprintf("%d workers failed", failed))
	} else if active > 0 {
		if mljob.Status.Phase != "Running" {
			mljob.Status.Phase = "Running"
			now := metav1.Now()
			mljob.Status.StartTime = &now
			r.setCondition(mljob, "Running", metav1.ConditionTrue, "WorkersStarted", "Training workers are running")
		}
	}

	return r.Status().Update(ctx, mljob)
}

// setCondition updates a condition in the MLJob status
func (r *MLJobReconciler) setCondition(mljob *trainingv1alpha1.MLJob, condType string, status metav1.ConditionStatus, reason, message string) {
	condition := metav1.Condition{
		Type:               condType,
		Status:             status,
		Reason:             reason,
		Message:            message,
		LastTransitionTime: metav1.Now(),
		ObservedGeneration: mljob.Generation,
	}
	meta.SetStatusCondition(&mljob.Status.Conditions, condition)
}

// cleanupResources performs cleanup when MLJob is deleted
func (r *MLJobReconciler) cleanupResources(ctx context.Context, mljob *trainingv1alpha1.MLJob) error {
	log := logf.FromContext(ctx)
	log.Info("Cleaning up resources for MLJob", "name", mljob.Name)
	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *MLJobReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&trainingv1alpha1.MLJob{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Named("mljob").
		Complete(r)
}




