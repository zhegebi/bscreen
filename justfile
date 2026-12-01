set shell         := ["bash", "-c"]
set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]


root              := justfile_directory()
frontend_dir        := root / "bscreen-frontend"
backend_dir        := root / "bscreen-backend"


# cross-platform tools
and := if os_family() == "windows" { ";" } else { "&&" }


# List all recipe
list:
    @just --list --unsorted


# Install dependencies
install:
    cd "{{frontend_dir}}" {{and}} npm install
    cd "{{backend_dir}}" {{and}} go mod tidy


# Frontend dev mode
_dev-frontend:
    cd "{{frontend_dir}}" {{and}} npm run dev

# Backend dev mode
[env('ENV', 'development')]
[env('GIN_MODE', 'debug')]
_dev-backend:
    cd "{{backend_dir}}" {{and}} go run .

# Dev mode
[parallel]
dev: _dev-frontend _dev-backend


# Frontend prod mode
_prod-frontend:
    cd "{{frontend_dir}}" {{and}} npm run build

# Backend prod mode
[env('ENV', 'production')]
[env('GIN_MODE', 'release')]
_prod-backend:
    cd "{{backend_dir}}" {{and}} go run .

# Prod mode: build frontend and run backend
[parallel]
prod: _prod-frontend _prod-backend


# Clean frontend
clean:
    cd "{{frontend_dir}}" {{and}} npm run clean
