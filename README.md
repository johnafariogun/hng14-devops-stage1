---

# HNG12 Stage 1 - DevOps API

This project is a minimal RESTful API built with Go, deployed on a Linux VPS behind an Nginx reverse proxy. It serves as a foundational exercise in process management and server configuration.

## Features
- **Endpoints**: `/`, `/health`, and `/me`.
- **Performance**: Sub-500ms response times.
- **Process Management**: Managed via `systemd` for 100% uptime.
- **Security**: Nginx reverse proxy architecture (no direct exposure of app port).

---

## Server Setup & Installation

Follow these steps to prepare your VPS for deployment.

### 1. Install Go (Latest Stable)
```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Download Go binary (Example for 1.22.0)
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz

# Extract and install
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Add to path
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
source ~/.profile

# Verify installation
go version
```

### 2. Install Nginx
```bash
sudo apt install nginx -y
sudo systemctl start nginx
sudo systemctl enable nginx
```

---

## Deployment Process

### 1. Build the Application
On your VPS, navigate to your project directory and compile the Go binary:
```bash
go build -o stage1-api main.go
```

### 2. Configure Systemd (Persistence)
To ensure the API runs after crashes or reboots, create a service file:
`sudo nano /etc/systemd/system/hng-api.service`

```ini
[Unit]
Description=HNG Stage 1 API
After=network.target

[Service]
User=ubuntu
Group=www-data
WorkingDirectory=/home/ubuntu/stage1-api
ExecStart=/home/ubuntu/stage1-api/stage1-api
Restart=always

[Install]
WantedBy=multi-user.target
```

**Enable the service:**
```bash
sudo systemctl daemon-reload
sudo systemctl start hng-api
sudo systemctl enable hng-api
```

### 3. Configure Nginx (Reverse Proxy)


Edit your default Nginx configuration:
`sudo nano /etc/nginx/sites-available/default`

Replace the `location /` block:
```nginx
server {
    listen 80;
    server_name your_vps_ip_or_domain;

    location / {
        proxy_pass http://localhost:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```
**Test and reload:**
```bash
sudo nginx -t
sudo systemctl restart nginx
```

---

## API Documentation

| Endpoint | Method | Description | Expected Response |
| :--- | :--- | :--- | :--- |
| `/` | `GET` | Root status | `{"message": "API is running"}` |
| `/health` | `GET` | Health check | `{"message": "healthy"}` |
| `/me` | `GET` | Personal info | `{"name": "...", "email": "...", "github": "..."}` |

### Sample Request
```bash
curl -i http://your-vps-ip/me
```

---

## 🔗 Project Links
- **Live URL**: `https://thejohn.online` (Base URL)
- **GitHub Repository**: `https://github.com/johnafariogun/hng14-devops-stage1`

## 📝 License
MIT License. Feel free to use.
