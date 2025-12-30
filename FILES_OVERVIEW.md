# ML Job Operator - File Structure Overview

## 📁 Repository File Structure

```
ml-job-operator/
├── 📄 README.md                          Main project README
├── 📄 README_GITHUB.md                   GitHub-optimized README with badges
├── 📄 LICENSE                            Apache 2.0 License
├── 📄 Makefile                          Standard build/deploy commands
├── 📄 Makefile.local                    Local development commands
├── 📄 Dockerfile                        Container build configuration
├── 📄 PROJECT                           Kubebuilder project metadata
│
├── 📚 Documentation/
│   ├── IMPLEMENTATION.md                 Architecture & design details
│   ├── QUICKSTART.md                    Usage guide with examples
│   ├── PROJECT_SUMMARY.md               Complete project overview
│   ├── GITHUB_SETUP.md                  GitHub publishing guide
│   └── QUICK_REFERENCE.md               Command reference & interview prep
│
├── 🔧 Configuration/
│   ├── .gitignore                       Git exclusions
│   ├── .golangci.yml                    Linter configuration
│   ├── .dockerignore                    Docker build exclusions
│   ├── go.mod                           Go module dependencies
│   └── go.sum                           Dependency checksums
│
├── 💻 Source Code/
│   ├── cmd/
│   │   └── main.go                      Controller entrypoint
│   │
│   ├── api/v1alpha1/
│   │   ├── groupversion_info.go         API group metadata
│   │   ├── mljob_types.go              ⭐ CRD type definitions (140 lines)
│   │   └── zz_generated.deepcopy.go    Auto-generated deepcopy
│   │
│   └── internal/
│       ├── controller/
│       │   ├── mljob_controller.go     ⭐ Main controller (600+ lines)
│       │   ├── mljob_controller_test.go Test file
│       │   └── suite_test.go           Test suite setup
│       │
│       └── grpc/
│           └── health_server.go        ⭐ gRPC health service (90 lines)
│
├── ⚙️ Kubernetes Configuration/
│   ├── config/
│   │   ├── crd/
│   │   │   └── bases/
│   │   │       └── training.example.com_mljobs.yaml  ⭐ Generated CRD
│   │   │
│   │   ├── rbac/
│   │   │   ├── role.yaml               Controller permissions
│   │   │   ├── role_binding.yaml       Role binding
│   │   │   ├── service_account.yaml    Service account
│   │   │   └── *_role.yaml            Additional RBAC configs
│   │   │
│   │   ├── manager/
│   │   │   └── manager.yaml           Controller deployment
│   │   │
│   │   ├── default/
│   │   │   └── kustomization.yaml     Default kustomize config
│   │   │
│   │   ├── prometheus/
│   │   │   └── monitor.yaml           Prometheus ServiceMonitor
│   │   │
│   │   └── samples/
│   │       └── training_v1alpha1_mljob.yaml  Sample CRD instance
│   │
│   └── examples/
│       ├── pytorch-training-job.yaml    ⭐ Simple 4-worker example
│       └── advanced-training-job.yaml   ⭐ Full-featured 8-worker example
│
├── 🔄 CI/CD/
│   └── .github/workflows/
│       ├── test.yml                     Unit tests workflow
│       ├── lint.yml                     Code quality checks
│       └── test-e2e.yml                End-to-end tests
│
├── 🧪 Testing/
│   └── test/
│       ├── e2e/
│       │   ├── e2e_suite_test.go       E2E test suite
│       │   └── e2e_test.go            E2E test cases
│       │
│       └── utils/
│           └── utils.go                Test utilities
│
└── 🏗️ Build Artifacts/ (not in git)
    └── bin/
        └── manager                      Compiled binary (74MB)
```

## ⭐ Key Files to Review

### Core Implementation (Must Read)

1. **[internal/controller/mljob_controller.go](internal/controller/mljob_controller.go)** (600+ lines)
   - Main controller reconciliation logic
   - Bin-packing GPU scheduler (lines 284-368)
   - Environment variable injection (lines 370-436)
   - Status tracking (lines 488-568)

2. **[api/v1alpha1/mljob_types.go](api/v1alpha1/mljob_types.go)** (140+ lines)
   - MLJob CRD definition
   - PyTorch configuration types
   - Resource limits structure
   - Status tracking types

3. **[internal/grpc/health_server.go](internal/grpc/health_server.go)** (90 lines)
   - gRPC health check implementation
   - Streaming health monitoring
   - Service status management

### Documentation (For Understanding)

4. **[IMPLEMENTATION.md](IMPLEMENTATION.md)**
   - Complete architecture overview
   - Design decisions and tradeoffs
   - Performance metrics
   - Technical deep-dive

5. **[QUICKSTART.md](QUICKSTART.md)**
   - Installation instructions
   - Usage examples
   - Troubleshooting guide
   - Common operations

6. **[PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)**
   - High-level project overview
   - Resume talking points
   - Interview preparation

### Examples (For Testing)

7. **[examples/pytorch-training-job.yaml](examples/pytorch-training-job.yaml)**
   - Simple 4-worker distributed training job
   - Good starting point for testing

8. **[examples/advanced-training-job.yaml](examples/advanced-training-job.yaml)**
   - Full-featured 8-worker job
   - Shows all configuration options
   - Includes ConfigMap and PVC examples

### Configuration (For Deployment)

9. **[config/crd/bases/training.example.com_mljobs.yaml](config/crd/bases/training.example.com_mljobs.yaml)**
   - Generated CRD manifest
   - Install with `kubectl apply -f`

10. **[Makefile.local](Makefile.local)**
    - Local development commands
    - Quick reference for developers

## 📊 File Statistics

| Category | Files | Lines |
|----------|-------|-------|
| Go Source Code | 8 | 1,000+ |
| Documentation | 7 | 2,000+ |
| Kubernetes Config | 25+ | 1,500+ |
| CI/CD Workflows | 3 | 200+ |
| Examples | 2 | 150+ |
| Configuration | 5 | 50+ |
| **Total** | **63** | **6,535+** |

## 🎯 Where to Start

**For Understanding the Project:**
1. Read [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md)
2. Review [IMPLEMENTATION.md](IMPLEMENTATION.md)
3. Study [mljob_types.go](api/v1alpha1/mljob_types.go)

**For Using the Project:**
1. Read [QUICKSTART.md](QUICKSTART.md)
2. Try [examples/pytorch-training-job.yaml](examples/pytorch-training-job.yaml)
3. Reference [Makefile.local](Makefile.local)

**For Contributing/Development:**
1. Review [mljob_controller.go](internal/controller/mljob_controller.go)
2. Check [.golangci.yml](.golangci.yml) for code standards
3. Run `make -f Makefile.local help`

**For Publishing to GitHub:**
1. Read [GITHUB_SETUP.md](GITHUB_SETUP.md)
2. Follow the 3-step process
3. Use [QUICK_REFERENCE.md](QUICK_REFERENCE.md) for commands

## 🔍 Code Hotspots

| Function | File | Line | Purpose |
|----------|------|------|---------|
| `scheduleGPUs()` | mljob_controller.go | 284 | Bin-packing algorithm |
| `buildEnvVars()` | mljob_controller.go | 370 | PyTorch DDP env setup |
| `updateStatus()` | mljob_controller.go | 488 | Status tracking |
| `Reconcile()` | mljob_controller.go | 63 | Main reconciliation |
| `reconcileStatefulSet()` | mljob_controller.go | 170 | Pod orchestration |
| `MLJobSpec` | mljob_types.go | 27 | CRD spec definition |
| `HealthServer` | health_server.go | 14 | gRPC health checks |

## 📝 File Naming Conventions

- `*_types.go` - API type definitions
- `*_controller.go` - Controller logic
- `*_test.go` - Test files
- `zz_generated_*.go` - Auto-generated code (don't edit)
- `*.yaml` - Kubernetes manifests
- `*.md` - Documentation
- `Makefile*` - Build/development commands

---

**All files are committed and ready to push to GitHub!** 🚀

See [GITHUB_SETUP.md](GITHUB_SETUP.md) for publishing instructions.
