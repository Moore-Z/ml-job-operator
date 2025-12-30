# ML Job Operator - Quick Start Guide

## Prerequisites

1. **Kubernetes Cluster** with GPU support
   ```bash
   # Verify cluster access
   kubectl cluster-info

   # Check GPU availability
   kubectl get nodes -o custom-columns=NAME:.metadata.name,GPUs:.status.capacity.'nvidia\.com/gpu'
   ```

2. **NVIDIA GPU Operator** (if not already installed)
   ```bash
   kubectl create ns gpu-operator
   helm install --wait --generate-name \
     -n gpu-operator --create-namespace \
     nvidia/gpu-operator
   ```

3. **Build Tools**
   - Go 1.24.6+
   - Docker
   - kubectl
   - make

## Installation

### Step 1: Install CRDs

```bash
# Install the Custom Resource Definition
make install

# Verify CRD installation
kubectl get crd mljobs.training.example.com
```

### Step 2: Deploy the Controller

**Option A: Run Locally (Development)**

```bash
# Run controller on your machine
make run
```

**Option B: Deploy to Cluster (Production)**

```bash
# Build and push the image
export IMG=<your-registry>/ml-job-operator:v1.0.0
make docker-build docker-push IMG=$IMG

# Deploy to cluster
make deploy IMG=$IMG

# Verify deployment
kubectl get deployment -n ml-job-operator-system
kubectl get pods -n ml-job-operator-system
```

## Usage Examples

### Example 1: Simple Single-GPU Training

Create a file `simple-job.yaml`:

```yaml
apiVersion: training.example.com/v1alpha1
kind: MLJob
metadata:
  name: simple-training
spec:
  replicas: 1
  gpuCount: 1
  image: nvidia/cuda:11.7.1-runtime-ubuntu20.04
  command: ["nvidia-smi"]
```

Apply and monitor:

```bash
kubectl apply -f simple-job.yaml

# Watch job status
kubectl get mljob simple-training -w

# Check logs
kubectl logs simple-training-0
```

### Example 2: Distributed PyTorch Training (4 Workers, 2 GPUs Each)

Create `distributed-training.yaml`:

```yaml
apiVersion: training.example.com/v1alpha1
kind: MLJob
metadata:
  name: pytorch-ddp-training
spec:
  replicas: 4
  gpuCount: 2
  image: pytorch/pytorch:2.0.0-cuda11.7-cudnn8-runtime
  schedulingPolicy: BestFit
  restartPolicy: OnFailure

  command: ["python", "-m", "torch.distributed.run"]
  args:
    - "--nproc_per_node=2"
    - "--nnodes=4"
    - "train.py"
    - "--epochs=100"
    - "--batch-size=64"

  pytorchConfig:
    backend: nccl
    masterPort: 29500
    enableRdma: false

  resourceLimits:
    cpu: "16"
    memory: "64Gi"
    cpuLimit: "32"
    memoryLimit: "128Gi"
```

Deploy and monitor:

```bash
kubectl apply -f distributed-training.yaml

# Watch all pods come up
kubectl get pods -l app=pytorch-ddp-training -w

# View master (rank 0) logs
kubectl logs pytorch-ddp-training-0 -f

# Check detailed status
kubectl describe mljob pytorch-ddp-training
```

Expected output from `kubectl get mljob`:

```
NAME                  PHASE     REPLICAS   GPUS   ACTIVE   AGE
pytorch-ddp-training  Running   4          2      4        2m
```

### Example 3: Multi-Node Training with Resource Limits

```yaml
apiVersion: training.example.com/v1alpha1
kind: MLJob
metadata:
  name: large-scale-training
spec:
  replicas: 8
  gpuCount: 4
  image: nvcr.io/nvidia/pytorch:24.01-py3
  schedulingPolicy: BestFit

  command: ["bash", "-c"]
  args:
    - |
      echo "Starting training on rank $RANK with $WORLD_SIZE workers"
      python -m torch.distributed.run \
        --nproc_per_node=$CUDA_VISIBLE_DEVICES \
        --nnodes=$WORLD_SIZE \
        --node_rank=$RANK \
        --master_addr=$MASTER_ADDR \
        --master_port=$MASTER_PORT \
        train_resnet.py \
          --model=resnet50 \
          --batch-size=256 \
          --epochs=90

  pytorchConfig:
    backend: nccl
    masterPort: 29500
    enableRdma: true

  resourceLimits:
    cpu: "32"
    memory: "256Gi"
    cpuLimit: "64"
    memoryLimit: "512Gi"
```

## Monitoring and Debugging

### Check Job Status

```bash
# List all MLJobs
kubectl get mljobs

# Detailed status with worker info
kubectl get mljob <job-name> -o yaml

# Watch status changes
kubectl get mljob <job-name> -w
```

### View Pod Information

```bash
# List all worker pods
kubectl get pods -l app=<job-name>

# Check pod scheduling and GPU allocation
kubectl describe pod <pod-name> | grep -A5 "Limits:\|Requests:"

# View pod events
kubectl get events --field-selector involvedObject.name=<pod-name>
```

### Debug Logs

```bash
# Controller logs (if running in cluster)
kubectl logs -n ml-job-operator-system deployment/ml-job-operator-controller-manager -f

# Worker logs
kubectl logs <job-name>-0  # Rank 0 (master)
kubectl logs <job-name>-1  # Rank 1
kubectl logs <job-name>-2  # Rank 2

# All worker logs
kubectl logs -l app=<job-name> --all-containers=true
```

### Check GPU Allocation

```bash
# GPU capacity and allocation per node
kubectl get nodes -o custom-columns=\
NAME:.metadata.name,\
GPU_CAPACITY:.status.capacity.'nvidia\.com/gpu',\
GPU_ALLOCATABLE:.status.allocatable.'nvidia\.com/gpu'

# Which node each worker is scheduled on
kubectl get pods -l app=<job-name> -o wide
```

### Test Network Connectivity

```bash
# Exec into a worker pod
kubectl exec -it <job-name>-0 -- bash

# Test connectivity to other workers
ping <job-name>-1.<job-name>-svc
ping <job-name>-2.<job-name>-svc

# Test DNS resolution
nslookup <job-name>-0.<job-name>-svc.default.svc.cluster.local
```

## Common Operations

### Scale a Running Job

```bash
# Update replicas (requires job restart)
kubectl patch mljob <job-name> --type='json' \
  -p='[{"op": "replace", "path": "/spec/replicas", "value": 8}]'
```

### Delete a Job

```bash
# Delete the MLJob (automatically cleans up StatefulSet, Service, Pods)
kubectl delete mljob <job-name>

# Force delete if stuck
kubectl delete mljob <job-name> --force --grace-period=0
```

### Update Job Configuration

```bash
# Edit job spec
kubectl edit mljob <job-name>

# Or apply updated YAML
kubectl apply -f updated-job.yaml
```

## Troubleshooting

### Job Stuck in "Pending" or "Scheduling"

```bash
# Check if enough GPU resources available
kubectl describe mljob <job-name> | grep -A10 "Conditions:"

# Check node GPU capacity
kubectl get nodes -o json | jq '.items[] | {name: .metadata.name, gpus: .status.capacity."nvidia.com/gpu"}'

# Check pod scheduling issues
kubectl describe pod <job-name>-0 | grep -A20 "Events:"
```

Common causes:
- Insufficient GPU resources
- Node affinity/taints preventing scheduling
- Image pull errors
- Resource quota exceeded

### Workers Failing to Start

```bash
# Check pod logs for errors
kubectl logs <job-name>-0

# Check pod status
kubectl describe pod <job-name>-0

# Verify image exists and is pullable
kubectl run test --image=<your-image> --rm -it -- echo "Success"
```

### Distributed Training Not Working

```bash
# Verify environment variables
kubectl exec <job-name>-0 -- env | grep -E "RANK|WORLD_SIZE|MASTER"

# Check if all workers can reach master
kubectl exec <job-name>-1 -- nc -zv <job-name>-0.<job-name>-svc 29500

# Verify NCCL can detect GPUs
kubectl exec <job-name>-0 -- python -c "import torch; print(torch.cuda.device_count())"
```

### Controller Issues

```bash
# Check controller logs
kubectl logs -n ml-job-operator-system \
  deployment/ml-job-operator-controller-manager -f

# Verify RBAC permissions
kubectl auth can-i create statefulsets --as=system:serviceaccount:ml-job-operator-system:ml-job-operator-controller-manager

# Restart controller
kubectl rollout restart deployment/ml-job-operator-controller-manager \
  -n ml-job-operator-system
```

## Performance Tuning

### Optimize GPU Scheduling

```yaml
# Use BestFit for maximum utilization
schedulingPolicy: BestFit

# Use Spread for fault tolerance
schedulingPolicy: Spread

# Use FirstFit for fastest scheduling
schedulingPolicy: FirstFit
```

### Enable RDMA for High-Performance Networking

```yaml
pytorchConfig:
  backend: nccl
  enableRdma: true
```

Requires:
- RDMA-capable network hardware
- RDMA drivers installed on nodes
- Proper network configuration

### Tune Resource Requests

```yaml
resourceLimits:
  # CPU: 2x the number of GPUs is a good starting point
  cpu: "16"  # For 8 GPUs

  # Memory: 8-16GB per GPU
  memory: "128Gi"  # For 8 GPUs

  # Set limits higher for burstable performance
  cpuLimit: "32"
  memoryLimit: "256Gi"
```

## Cleanup

### Remove All Jobs

```bash
kubectl delete mljobs --all
```

### Uninstall Operator

```bash
# Remove deployment
make undeploy

# Remove CRDs
make uninstall
```

## Next Steps

- Read [IMPLEMENTATION.md](./IMPLEMENTATION.md) for architecture details
- See [examples/](./examples/) for more sample configurations
- Contribute improvements via GitHub pull requests

## Support

For issues and questions:
- Check controller logs first
- Review pod events and logs
- Verify GPU availability and scheduling
- Consult the [troubleshooting section](#troubleshooting)
