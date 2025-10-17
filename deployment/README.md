# Kitly Docker Swarm Deployment

This directory contains all the necessary files and scripts to deploy the Kitly application using Docker Swarm with automated orchestration.

## Files Overview

### Main Deployment Script
- **`deploy.sh`** - Main deployment script that orchestrates the entire setup (Docker, Swarm, Networks, and all services)

### Service Deployment Scripts
- **`deploy_portainer.sh`** - Deploys Portainer container management UI
- **`deploy_mongodb.sh`** - Deploys MongoDB database
- **`deploy_kitly.sh`** - Deploys Kitly Frontend and Backend services

### Stack Configuration Files
- **`portainer/portainer-agent-stack.yml`** - Portainer stack configuration with agent
- **`mongodb/mongodb-stack.yml`** - MongoDB stack configuration with volumes
- **`kitly/kitly-app-stack.yml`** - Kitly Frontend and Backend stack configuration
- **`kitly-stack.yml`** - Complete all-in-one stack file (legacy)

## Prerequisites

- Fresh Linux VM (Ubuntu 22.04 LTS or 24.04 LTS recommended)
- SSH access to the VM
- Sudo privileges
- Minimum 2GB RAM, 2 CPU cores recommended

## Quick Start

### 1. Copy Deployment Files to Your Server

```bash
scp -r deployment user@your-vm-ip:/home/user/
```

### 2. SSH into Your Server

```bash
ssh user@your-vm-ip
cd deployment
```

### 3. Run the Main Deployment Script

```bash
sudo ./deploy.sh
```

This single command will:
- ✅ Install Docker Engine (if not present)
- ✅ Install Docker Compose plugin
- ✅ Add user to docker group
- ✅ Initialize Docker Swarm mode
- ✅ Create required overlay networks (`agent_network`, `kitly-network`)
- ✅ Deploy Portainer for container management
- ✅ Deploy MongoDB database with persistent volumes
- ✅ Deploy Kitly Backend API
- ✅ Deploy Kitly Frontend application

## Deployment Commands

### Main Commands

```bash
sudo ./deploy.sh          # Full deployment (default)
sudo ./deploy.sh install  # Same as above
sudo ./deploy.sh status   # Show current Docker and service status
sudo ./deploy.sh help     # Show help message
```

### Individual Service Deployment

If you want to deploy services separately:

```bash
# Deploy only Portainer
sudo bash ./deploy_portainer.sh

# Deploy only MongoDB
sudo bash ./deploy_mongodb.sh

# Deploy only Kitly application (Frontend + Backend)
sudo bash ./deploy_kitly.sh
```

## Accessing Services

After successful deployment, access your services at:

| Service | URL | Description |
|---------|-----|-------------|
| **Kitly Frontend** | `http://YOUR_VM_IP:3000` | Main application UI |
| **Kitly Backend API** | `http://YOUR_VM_IP:8080` | REST API endpoints |
| **MongoDB** | `mongodb://YOUR_VM_IP:27017` | Database (use MongoDB client) |
| **Portainer** | `http://YOUR_VM_IP:9001` | Container management UI |

**Note:** Replace `YOUR_VM_IP` with your actual server IP address.

### Default Credentials

**MongoDB:**
- Username: `admin`
- Password: `admin123`
- Database: `kitlydb`

**Kitly Admin:**
- Email: `admin@kitly.com`
- Password: `admin123`

⚠️ **Security Warning:** Change these credentials before production use!

## Docker Images Used

The deployment uses the following public images from Docker Hub:

- **Backend:** `naankaran/kitly-backend:latest`
- **Frontend:** `naankaran/kitly-frontend:latest`
- **Database:** `mongo:7.0`
- **Portainer:** `portainer/portainer-ce:latest`
- **Portainer Agent:** `portainer/agent:latest`

Images are automatically pulled during deployment.

## Network Architecture

The deployment creates two overlay networks:

1. **`agent_network`** - For Portainer and its agents
2. **`kitly-network`** - For MongoDB, Backend, and Frontend communication

Both networks use the overlay driver for cross-host communication in Swarm mode.

## Volume Management

Persistent data is stored in Docker volumes:

- **`portainer_data`** - Portainer configuration and data
- **`mongodb_data`** - MongoDB database files
- **`mongodb_config`** - MongoDB configuration files

## Monitoring and Management

### View Service Status

```bash
docker service ls
```

### View Service Logs

```bash
docker service logs portainer_portainer
docker service logs mongodb_mongodb
docker service logs kitly_backend
docker service logs kitly_frontend
```

### View Running Containers

```bash
docker ps
```

### View Networks

```bash
docker network ls
```

### View Volumes

```bash
docker volume ls
```

### Scale Services

```bash
docker service scale kitly_backend=3
docker service scale kitly_frontend=2
```

## Configuration

### MongoDB Configuration

Edit `mongodb/mongodb-stack.yml` to modify:
- Root username/password
- Database name
- Port mapping
- Volume mounts
- Resource limits

### Kitly Application Configuration

Edit `kitly/kitly-app-stack.yml` to modify:
- MongoDB connection URI
- JWT secret key
- Admin credentials
- API port
- Frontend port
- Environment variables

### Portainer Configuration

Edit `portainer/portainer-agent-stack.yml` to modify:
- Portainer web UI port
- Agent configuration
- TLS settings

## Troubleshooting

### Docker Installation Issues

```bash
# Check Docker version
docker --version

# Check Docker service status
sudo systemctl status docker

# Restart Docker service
sudo systemctl restart docker
```

### Swarm Issues

```bash
# Check Swarm status
docker info | grep Swarm

# Re-initialize Swarm (if needed)
docker swarm leave --force
docker swarm init
```

### Network Issues

```bash
# List networks
docker network ls

# Remove and recreate network
docker network rm agent_network
docker network create --driver overlay --scope swarm --attachable agent_network
```

### Service Deployment Failures

```bash
# Check service status
docker service ps <service-name> --no-trunc

# View detailed logs
docker service logs <service-name> --follow

# Remove and redeploy stack
docker stack rm <stack-name>
sleep 10
docker stack deploy -c <stack-file> <stack-name>
```

### Port Already in Use

If ports are already in use, either:
1. Stop the conflicting service
2. Modify port mappings in the stack YAML files

### Permission Denied Errors

```bash
# Add user to docker group
sudo usermod -aG docker $USER

# Log out and log back in, or run:
newgrp docker
```

## Firewall Configuration

Ensure the following ports are open:

```bash
# Using UFW (Ubuntu)
sudo ufw allow 3000/tcp    # Frontend
sudo ufw allow 8080/tcp    # Backend
sudo ufw allow 9001/tcp    # Portainer
sudo ufw allow 27017/tcp   # MongoDB (optional, for external access)
sudo ufw allow 2377/tcp    # Docker Swarm (for multi-node)
sudo ufw allow 7946/tcp    # Docker Swarm (for multi-node)
sudo ufw allow 4789/udp    # Docker Swarm overlay network

# Reload firewall
sudo ufw reload
```

## Cleanup

### Remove All Services

```bash
docker stack rm portainer
docker stack rm mongodb
docker stack rm kitly
```

### Remove All Volumes (⚠️ Data Loss!)

```bash
docker volume rm portainer_data mongodb_data mongodb_config
```

### Remove Networks

```bash
docker network rm agent_network kitly-network
```

### Leave Swarm Mode

```bash
docker swarm leave --force
```

## Security Best Practices

### For Production Deployment:

1. **Change Default Passwords**
   - Update MongoDB credentials in stack files
   - Change Kitly admin password
   - Set strong JWT secret

2. **Use Docker Secrets**
   ```bash
   echo "my-secure-password" | docker secret create mongodb_password -
   ```

3. **Enable HTTPS**
   - Use reverse proxy (Nginx/Traefik)
   - Install SSL certificates (Let's Encrypt)

4. **Restrict Network Access**
   - Limit MongoDB access to backend only
   - Use firewall rules to restrict access by IP

5. **Regular Updates**
   ```bash
   docker service update --image naankaran/kitly-backend:latest kitly_backend
   docker service update --image naankaran/kitly-frontend:latest kitly_frontend
   ```

6. **Enable Docker Content Trust**
   ```bash
   export DOCKER_CONTENT_TRUST=1
   ```

## Multi-Node Swarm Setup

To add worker nodes to your Swarm cluster:

1. **Get join token on manager node:**
   ```bash
   docker swarm join-token worker
   ```

2. **Run the join command on worker nodes:**
   ```bash
   docker swarm join --token SWMTKN-xxx-xxx manager-ip:2377
   ```

3. **Verify nodes:**
   ```bash
   docker node ls
   ```

## Support and Documentation

- **Docker Documentation:** https://docs.docker.com
- **Docker Swarm Guide:** https://docs.docker.com/engine/swarm/
- **Portainer Documentation:** https://docs.portainer.io

## License

This deployment configuration is part of the Kitly project.
