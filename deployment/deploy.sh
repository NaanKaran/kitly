#!/bin/bash

# Docker and Docker Swarm installation script
# This script will install Docker and initialize Swarm mode
set -e

# Colors for output formatting
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to install Docker on Ubuntu
install_docker() {
    print_status "Installing Docker Engine on Ubuntu..."

    # Update package index
    print_status "Updating package index..."
    sudo apt-get update -y

    # Install prerequisites
    print_status "Installing prerequisites..."
    sudo apt-get install -y ca-certificates curl

    # Set up Docker's apt repository
    print_status "Setting up Docker apt repository..."
    sudo install -m 0755 -d /etc/apt/keyrings
    sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
    sudo chmod a+r /etc/apt/keyrings/docker.asc

    # Add Docker repository to apt sources
    echo \
      "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu \
      $(. /etc/os-release && echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}") stable" | \
      sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

    # Update package index again
    sudo apt-get update -y

    # Install Docker packages
    print_status "Installing Docker CE, CLI, containerd, and plugins..."
    sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

    # Add current user to docker group (optional, for non-root access)
    if [ -n "$SUDO_USER" ]; then
        print_status "Adding user $SUDO_USER to docker group..."
        sudo usermod -aG docker $SUDO_USER
        print_warning "You may need to log out and back in for group changes to take effect."
    fi

    # Verify Docker installation
    print_status "Verifying Docker installation..."
    if sudo docker run hello-world > /dev/null 2>&1; then
        print_success "Docker installed and verified successfully!"
        return 0
    else
        print_error "Docker installation verification failed"
        return 1
    fi
}

# Function to check if Docker is installed
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed."
        return 1
    fi
    return 0
}

# Function to check if Docker Swarm is active
check_swarm() {
    if ! docker info 2>/dev/null | grep -q "Swarm: active"; then
        print_error "Docker Swarm is not active."
        return 1
    fi
    return 0
}

# Function to initialize Docker Swarm if not active
init_swarm() {
    print_status "Initializing Docker Swarm..."

    # Try to detect a valid manager IP
    MANAGER_IP=$(ip -4 addr show scope global | grep inet | grep -v docker | grep -v 127.0.0.1 | awk '{print $2}' | cut -d/ -f1 | head -n 1)

    if [[ -z "$MANAGER_IP" ]]; then
        print_error "Could not determine a valid manager IP. Trying default..."
        if docker swarm init; then
            print_success "Docker Swarm initialized successfully (auto mode)."
            return 0
        else
            print_error "Failed to initialize Docker Swarm even in auto mode."
            return 1
        fi
    fi

    print_status "Using manager IP: $MANAGER_IP"

    if docker swarm init --advertise-addr "$MANAGER_IP"; then
        print_success "Docker Swarm initialized successfully with manager IP: $MANAGER_IP"
        print_status "Run 'docker swarm join-token worker' to add workers."
    else
        print_error "Advertised IP failed. Retrying with auto mode..."
        docker swarm init && print_success "Docker Swarm initialized (auto mode)."
    fi
}

# Main deployment function
main() {
    print_status "Starting Docker and Docker Swarm installation..."
    echo

    # # Check if running as root or with sudo
    # if [ "$EUID" -ne 0 ]; then
    #     print_error "This script must be run with sudo"
    #     exit 1
    # fi

    # Check and install Docker if needed
    if ! check_docker; then
        install_docker
        # After installing Docker, initialize Swarm
        if check_docker; then
            init_swarm
        else
            print_error "Docker installation failed. Exiting."
            exit 1
        fi
    else
        print_success "Docker is already installed."

        # Check and initialize Swarm if needed
        if ! check_swarm; then
            init_swarm
        else
            print_success "Docker Swarm is already active."
        fi
    fi

    echo
    print_success "Setup completed successfully!"
    echo
    print_status "Docker version: $(docker --version)"
    print_status "Docker Compose version: $(docker compose version)"
    echo

    # Create overlay network for Portainer if it doesn't exist
    print_status "Checking for Portainer network..."
    if ! docker network ls --filter "name=agent_network" --format "{{.Name}}" | grep -q "^agent_network$"; then
        print_status "Creating agent_network swarm overlay network..."
        docker network create --driver overlay --scope swarm --attachable agent_network
        print_success "Network agent_network created"
    else
        print_success "Network agent_network already exists"
    fi

    # Create overlay network for Kitly application if it doesn't exist
    print_status "Checking for Kitly application network..."
    if ! docker network ls --filter "name=kitly-network" --format "{{.Name}}" | grep -q "^kitly-network$"; then
        print_status "Creating kitly-network swarm overlay network..."
        docker network create --driver overlay --scope swarm --attachable kitly-network
        print_success "Network kitly-network created"
    else
        print_success "Network kitly-network already exists"
    fi

    # Deploy Portainer
    print_status "Portainer installing..."
    if [ -f "./deploy_portainer.sh" ]; then
        chmod +x ./deploy_portainer.sh
        bash ./deploy_portainer.sh
    else
        print_warning "deploy_portainer.sh not found. Skipping Portainer installation."
    fi

    echo

    # Deploy MongoDB
    print_status "MongoDB installing..."
    if [ -f "./deploy_mongodb.sh" ]; then
        chmod +x ./deploy_mongodb.sh
        bash ./deploy_mongodb.sh
    else
        print_warning "deploy_mongodb.sh not found. Skipping MongoDB installation."
    fi

    echo

    # Deploy Kitly Application (Frontend & Backend)
    print_status "Kitly application installing..."
    if [ -f "./deploy_kitly.sh" ]; then
        chmod +x ./deploy_kitly.sh
        bash ./deploy_kitly.sh
    else
        print_warning "deploy_kitly.sh not found. Skipping Kitly application installation."
    fi

    echo
    print_success "All deployments completed!"
    echo
    print_status "===== Deployment Summary ====="
    print_status "Portainer UI: http://$(hostname -I | awk '{print $1}'):9001"
    print_status "Kitly Frontend: http://$(hostname -I | awk '{print $1}'):3000"
    print_status "Kitly Backend: http://$(hostname -I | awk '{print $1}'):8080"
    print_status "MongoDB: mongodb://$(hostname -I | awk '{print $1}'):27017"
    echo
    print_status "To check service status: docker service ls"
    print_status "To check logs: docker service logs <service-name>"
}

# Function to show current status
show_status() {
    print_status "Current system status:"
    echo

    if command -v docker &> /dev/null; then
        echo "Docker version: $(docker --version)"
        echo "Docker Compose version: $(docker compose version)"
    else
        echo "Docker: Not installed"
    fi

    if docker info 2>/dev/null | grep -q "Swarm: active"; then
        echo "Docker Swarm: Active"
        echo
        echo "Nodes:"
        docker node ls
        echo
        echo "Services:"
        docker service ls
    else
        echo "Docker Swarm: Not active"
    fi
}

# Show usage if no arguments provided
if [ $# -eq 0 ]; then
    echo "Usage: $0 [install|status|help]"
    echo "  install  - Install Docker and initialize Docker Swarm (default)"
    echo "  status   - Show current Docker and Swarm status"
    echo "  help     - Show this help message"
    echo
    echo "Running without arguments will install Docker and Docker Swarm."
    echo
    main
    exit 0
fi

# Parse command line arguments
case $1 in
    install)
        main
        ;;
    status)
        show_status
        ;;
    help)
        echo "Usage: $0 [install|status|help]"
        echo "  install  - Install Docker and initialize Docker Swarm (default)"
        echo "  status   - Show current Docker and Swarm status"
        echo "  help     - Show this help message"
        ;;
    *)
        print_error "Unknown option: $1"
        echo "Usage: $0 [install|status|help]"
        exit 1
        ;;
esac
