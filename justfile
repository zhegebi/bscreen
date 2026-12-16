set shell         := ["bash", "-c"]
set windows-shell := ["powershell.exe", "-NoLogo", "-Command"]


root              := justfile_directory()
frontend_dir      := root / "bscreen-frontend"
backend_dir       := root / "bscreen-backend"


# cross-platform tools
and := if os_family() == "windows" { ";" } else { "&&" }
build_script := if os() == "windows" { "build:win" } else if os() == "macos" { "build:mac" } else { "build:linux" }
# drop output when doing compile check: NUL on Windows, /dev/null on other systems
devnull := if os_family() == "windows" { "NUL" } else { "/dev/null" }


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
[env('JWT_SECRET', 'dev-secret')]
[env('LIVEKIT_URL', 'ws://127.0.0.1:7880')]
[env('LIVEKIT_API_KEY', 'devkey')]
[env('LIVEKIT_API_SECRET', 'secret')]
_dev-backend:
    cd "{{backend_dir}}" {{and}} go run .

# Livekit dev mode
_dev-livekit:
    livekit-server --dev

# Dev mode: including frontend, backend and livekit-server
[parallel]
dev: _dev-frontend _dev-backend _dev-livekit


# Build frontend for current OS
build:
    cd "{{frontend_dir}}" {{and}} npm run {{build_script}}


# Check frontend and backend code
check:
    cd "{{frontend_dir}}" {{and}} npm run typecheck
    cd "{{frontend_dir}}" {{and}} npm run lint
    cd "{{backend_dir}}" {{and}} go build -o {{devnull}} ./...


# Backend prod mode
[env('ENV', 'production')]
[env('GIN_MODE', 'release')]
prod:
    cd "{{backend_dir}}" {{and}} go run .


# Clean frontend
clean:
    cd "{{frontend_dir}}" {{and}} npm run clean
