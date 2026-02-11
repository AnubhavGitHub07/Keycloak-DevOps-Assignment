# Keycloak on Kubernetes - Automated Deployment

[![Kubernetes](https://img.shields.io/badge/Kubernetes-326CE5?style=for-the-badge&logo=kubernetes&logoColor=white)](https://kubernetes.io/)
[![Pulumi](https://img.shields.io/badge/Pulumi-8A3391?style=for-the-badge&logo=pulumi&logoColor=white)](https://pulumi.com/)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org/)
[![Keycloak](https://img.shields.io/badge/Keycloak-4D4D4D?style=for-the-badge&logo=keycloak&logoColor=white)](https://www.keycloak.org/)

> **Fully automated Keycloak Identity and Access Management deployment on local Kubernetes using Infrastructure as Code**

## 📋 Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Project Structure](#project-structure)
- [Configuration](#configuration)
- [Access Keycloak](#access-keycloak)
- [Security Considerations](#security-considerations)
- [Troubleshooting](#troubleshooting)
- [Cleanup](#cleanup)
- [Time Spent](#time-spent)
- [License](#license)

## 🎯 Overview

This project provides a complete Infrastructure as Code (IaC) solution for deploying Keycloak on a local Kubernetes cluster. Built with Pulumi and Go, it demonstrates DevOps best practices including automation, security hardening, and reproducible deployments.

**Keycloak** is an open-source Identity and Access Management solution that provides:
- Single Sign-On (SSO)
- User Federation
- Identity Brokering
- Social Login
- Admin Console

## 🏗️ Architecture
```
┌─────────────────────────────────────────────────────────┐
│                    Local Machine                        │
│                                                         │
│  ┌───────────────────────────────────────────────────┐  │
│  │         K3s Kubernetes Cluster                    │  │
│  │                                                   │  │
│  │  ┌─────────────────┐      ┌──────────────────┐  │  │
│  │  │   Keycloak Pod  │◄─────┤  Keycloak Service│  │  │
│  │  │   (Container)   │      │   (ClusterIP)    │  │  │
│  │  └─────────────────┘      └──────────────────┘  │  │
│  │           ▲                         ▲            │  │
│  │           │                         │            │  │
│  │  ┌────────┴─────────────────────────┴─────────┐  │  │
│  │  │         Traefik Ingress Controller         │  │  │
│  │  │    (HTTPS/TLS Termination + Routing)       │  │  │
│  │  └────────────────────────────────────────────┘  │  │
│  │           ▲                                      │  │
│  └───────────┼──────────────────────────────────────┘  │
│              │                                         │
└──────────────┼─────────────────────────────────────────┘
               │
        https://keycloak.local
        (Browser Access)
```

### Components

- **K3s**: Lightweight Kubernetes distribution perfect for local development
- **Pulumi**: Infrastructure as Code framework using Go
- **Keycloak**: Open-source IAM solution (v23.0.0+)
- **Traefik**: Ingress controller with automatic HTTPS
- **Self-signed TLS**: SSL/TLS certificates for secure HTTPS access

## ✨ Features

- ✅ **Fully Automated**: One-command deployment
- ✅ **Infrastructure as Code**: Written in Go using Pulumi
- ✅ **Secure by Default**: HTTPS enabled with TLS certificates
- ✅ **Reproducible**: Destroy and recreate identical environments
- ✅ **Security Hardening**: Non-root containers, network policies, resource limits
- ✅ **Production-Ready**: Following Kubernetes best practices
- ✅ **Well Documented**: Comprehensive README and inline code comments

## 📦 Prerequisites

### System Requirements

- **OS**: macOS, Linux, or Windows (WSL2)
- **RAM**: Minimum 4GB available
- **Disk**: 10GB free space
- **CPU**: 2+ cores recommended

### Required Tools

| Tool | Version | Purpose |
|------|---------|---------|
| [Docker](https://docs.docker.com/get-docker/) | 20.10+ | Container runtime |
| [kubectl](https://kubernetes.io/docs/tasks/tools/) | 1.24+ | Kubernetes CLI |
| [k3d](https://k3d.io/) | 5.0+ | Local K3s cluster manager |
| [Go](https://golang.org/dl/) | 1.20+ | Programming language |
| [Pulumi](https://www.pulumi.com/docs/get-started/install/) | 3.0+ | Infrastructure as Code |
| [Git](https://git-scm.com/) | 2.0+ | Version control |

### Installation Commands (macOS)
```bash
# Install Homebrew (if not installed)
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install all required tools
brew install kubectl k3d go pulumi git

# Verify installations
kubectl version --client
k3d version
go version
pulumi version
```

### Installation Commands (Linux)
```bash
# Install kubectl
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl

# Install k3d
wget -q -O - https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | bash

# Install Go
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc

# Install Pulumi
curl -fsSL https://get.pulumi.com | sh
```

## 🚀 Quick Start

### 1. Clone the Repository
```bash
git clone https://github.com/YOUR_USERNAME/keycloak-k8s-pulumi.git
cd keycloak-k8s-pulumi
```

### 2. Initialize Pulumi
```bash
# Login to local Pulumi backend (no cloud account needed)
pulumi login --local

# Install Go dependencies
cd pulumi
go mod download
```

### 3. Create Kubernetes Cluster
```bash
# Create K3s cluster with proper port forwarding
k3d cluster create keycloak-cluster \
  --servers 1 \
  --agents 1 \
  --port "8080:80@loadbalancer" \
  --port "8443:443@loadbalancer"

# Verify cluster is running
kubectl get nodes
```

### 4. Deploy Keycloak
```bash
# Deploy infrastructure using Pulumi
cd pulumi
pulumi stack init dev
pulumi up

# Review the proposed changes and confirm with 'yes'
```

**Deployment takes approximately 3-5 minutes.**

### 5. Configure Local DNS

Add this entry to your `/etc/hosts` file:
```bash
# Open hosts file
sudo nano /etc/hosts

# Add this line:
127.0.0.1  keycloak.local

# Save and exit (Ctrl+X, then Y, then Enter)
```

### 6. Access Keycloak

Open your browser and navigate to:
```
https://keycloak.local:8443
```

**Note**: You'll see a security warning because we're using self-signed certificates. This is expected for local development.

- Click "Advanced"
- Click "Proceed to keycloak.local (unsafe)"

## 🔐 Access Credentials

### Keycloak Admin Console
```
URL:      https://keycloak.local:8443
Username: admin
Password: admin123
```

**⚠️ Important**: Change the admin password immediately after first login in production environments.

### Access Admin Console

1. Navigate to `https://keycloak.local:8443`
2. Click "Administration Console"
3. Login with credentials above
4. You'll see the Keycloak admin dashboard

## 📁 Project Structure
```
keycloak-k8s-pulumi/
│
├── pulumi/                      # Pulumi Infrastructure Code
│   ├── main.go                  # Main Pulumi program
│   ├── go.mod                   # Go module dependencies
│   ├── go.sum                   # Dependency checksums
│   ├── Pulumi.yaml              # Pulumi project configuration
│   └── Pulumi.dev.yaml          # Stack-specific configuration
│
├── kubernetes/                  # Raw Kubernetes manifests (reference)
│   ├── keycloak-deployment.yaml
│   ├── keycloak-service.yaml
│   └── keycloak-ingress.yaml
│
├── scripts/                     # Automation scripts
│   ├── setup.sh                 # Complete setup automation
│   ├── cleanup.sh               # Cleanup script
│   └── verify-tools.sh          # Prerequisites checker
│
├── docs/                        # Additional documentation
│   ├── ARCHITECTURE.md          # Detailed architecture
│   ├── SECURITY.md              # Security considerations
│   └── TROUBLESHOOTING.md       # Common issues and solutions
│
├── .gitignore                   # Git ignore rules
├── README.md                    # This file
└── LICENSE                      # MIT License
```

## ⚙️ Configuration

### Customizing Deployment

Edit `pulumi/Pulumi.dev.yaml` to customize:
```yaml
config:
  keycloak-k8s:namespace: keycloak        # Kubernetes namespace
  keycloak-k8s:keycloakVersion: "23.0"   # Keycloak version
  keycloak-k8s:adminUsername: admin       # Admin username
  keycloak-k8s:adminPassword: admin123    # Admin password (change this!)
  keycloak-k8s:replicas: 1                # Number of replicas
```

Apply changes:
```bash
pulumi up
```

### Resource Limits

Modify in `pulumi/main.go`:
```go
Resources: &corev1.ResourceRequirementsArgs{
    Requests: corev1.ResourceListArgs{
        "memory": pulumi.String("512Mi"),
        "cpu":    pulumi.String("500m"),
    },
    Limits: corev1.ResourceListArgs{
        "memory": pulumi.String("1Gi"),
        "cpu":    pulumi.String("1000m"),
    },
}
```

## 🔒 Security Considerations

This deployment implements several security best practices:

### Implemented Security Measures

✅ **HTTPS/TLS Encryption**
- Self-signed certificates for local development
- All traffic encrypted in transit

✅ **Non-Root Containers**
- Keycloak runs as non-root user (UID 1000)
- Reduced attack surface

✅ **Resource Limits**
- CPU and memory limits prevent resource exhaustion
- Protects cluster from runaway processes

✅ **Network Policies** (Optional)
- Can be enabled to restrict pod-to-pod communication
- Principle of least privilege

✅ **Read-Only Root Filesystem** (Optional)
- Can be enabled for additional security
- Prevents container modification

✅ **Secrets Management**
- Admin credentials stored in Kubernetes Secrets
- Not hardcoded in deployment files

### Production Recommendations

For production deployments, additionally implement:

- ⚠️ Use proper CA-signed SSL certificates
- ⚠️ Enable database persistence (PostgreSQL/MySQL)
- ⚠️ Implement proper backup strategy
- ⚠️ Use stronger admin passwords
- ⚠️ Enable audit logging
- ⚠️ Implement monitoring and alerting
- ⚠️ Use Kubernetes Network Policies
- ⚠️ Regular security updates and patching

## 🐛 Troubleshooting

### Common Issues

#### 1. Port Already in Use
```bash
Error: Failed to create cluster: port 8080 is already in use

# Solution: Stop the service using the port or use different ports
k3d cluster create keycloak-cluster \
  --port "9080:80@loadbalancer" \
  --port "9443:443@loadbalancer"
```

#### 2. Pods Not Starting
```bash
# Check pod status
kubectl get pods -n keycloak

# View pod logs
kubectl logs -n keycloak <pod-name>

# Describe pod for events
kubectl describe pod -n keycloak <pod-name>
```

#### 3. Cannot Access Keycloak
```bash
# Verify /etc/hosts entry
cat /etc/hosts | grep keycloak.local

# Check ingress
kubectl get ingress -n keycloak

# Check service
kubectl get svc -n keycloak
```

#### 4. Certificate Errors

This is expected with self-signed certificates. In your browser:
- Chrome/Edge: Type `thisisunsafe` on the warning page
- Firefox: Click "Advanced" → "Accept the Risk and Continue"

### Verification Commands
```bash
# Check cluster status
k3d cluster list
kubectl cluster-info

# Check all resources in keycloak namespace
kubectl get all -n keycloak

# Check ingress controller
kubectl get pods -n kube-system | grep traefik

# Port forwarding (alternative access method)
kubectl port-forward -n keycloak svc/keycloak 8080:8080
# Then access at http://localhost:8080
```

## 🧹 Cleanup

### Remove Keycloak Deployment Only
```bash
cd pulumi
pulumi destroy
```

### Delete Entire Cluster
```bash
k3d cluster delete keycloak-cluster
```

### Complete Cleanup
```bash
# Delete cluster
k3d cluster delete keycloak-cluster

# Remove Pulumi state
cd pulumi
rm -rf .pulumi/

# Remove hosts entry
sudo nano /etc/hosts
# Remove the line: 127.0.0.1  keycloak.local
```

## ⏱️ Time Spent

**Total Time**: ~7 hours

Breakdown:
- Environment Setup & Learning: 1.5 hours
- Pulumi Code Development: 2 hours
- Kubernetes Configuration: 1.5 hours
- HTTPS & Security Setup: 1 hour
- Testing & Debugging: 0.5 hours
- Documentation: 0.5 hours

## 🎓 What I Learned

- Infrastructure as Code with Pulumi and Go
- Kubernetes deployment patterns and best practices
- Ingress controllers and TLS certificate management
- Container security hardening techniques
- Local Kubernetes development with K3s/K3d

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📚 Additional Resources

- [Keycloak Documentation](https://www.keycloak.org/documentation)
- [Pulumi Kubernetes Guide](https://www.pulumi.com/docs/clouds/kubernetes/)
- [K3s Documentation](https://docs.k3s.io/)
- [Kubernetes Best Practices](https://kubernetes.io/docs/concepts/configuration/overview/)

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.


**Made with ❤️ for the DevOps community**