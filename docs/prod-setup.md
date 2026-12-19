
## Set Up Directory Structure and User

Create a dedicated system user with no login shell so a compromised service cannot access a shell or root privileges
```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin location-tracker
sudo mkdir -p /opt/location-tracker /etc/location-tracker
sudo mv location-tracker /opt/location-tracker/location-tracker
sudo chown -R location-tracker:location-tracker /opt/location-tracker
sudo chmod 750 /opt/location-tracker/location-tracker
```

## Manage Secrets and Configuration

Store environment variables in a restricted file rather than hardcoding them in the unit file.

**`/etc/location-tracker/location-tracker.env`**
```env
PORT=8080
DATABASE_URL=postgres://user:pass@localhost:5432/db
```
Lock down permissions so only root and the service user can read it:
```bash
sudo chown root:location-tracker /etc/location-tracker/location-tracker.env
sudo chmod 640 /etc/location-tracker/location-tracker.env
```

## Create the systemd Unit File

**`/etc/systemd/system/location-tracker.service`**
```ini
[Unit]
Description=My Go Application
After=network.target

[Service]
Type=simple
User=location-tracker
Group=location-tracker
WorkingDirectory=/opt/location-tracker
ExecStart=/opt/location-tracker/location-tracker-linux-amd64
EnvironmentFile=/etc/location-tracker/location-tracker.env

# Restart automatically on failure
Restart=on-failure
RestartSec=5s

# Hardening & limits
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
```

## Enable and Start the Service

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now location-tracker
```
