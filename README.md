# SecureCore B2B Auth Platform

An enterprise-grade, multi-tenant B2B authentication platform. This project utilizes a native Go Fiber backend for high-performance cryptographic token verification and session management, paired with a Next.js (App Router) frontend, and backed by Zitadel for core identity provisioning.

## 🏗️ Architecture Stack
* **Frontend:** Next.js 16 (React, Turbopack), TailwindCSS
* **Backend:** Go (Fiber v2), native JWT validation
* **Identity Provider:** Zitadel (OIDC/Native API integration)
* **Datastore:** PostgreSQL / Redis (for sub-millisecond session revocation)

---

## 🚀 Getting Started

Follow these steps to safely run the environment locally. 

### 1. Prerequisites
Ensure you have the following installed on your machine:
* [Go](https://go.dev/doc/install) (v1.21 or higher)
* [Node.js](https://nodejs.org/) (v18 or higher)
* [Docker Desktop](https://www.docker.com/products/docker-desktop/) (Required for local Zitadel/DB instances)

### 2. Environment Configuration
For security, environment variables are strictly excluded from version control. You must create them locally.

**Backend Setup:**
1. Navigate to the `backend` directory (or root, depending on your structure).
2. Duplicate the `.env.example` file and rename it to `.env`.
3. Fill in your local Zitadel keys, Database URIs, and JWT Secret.

**Frontend Setup:**
1. Navigate to the `frontend` directory.
2. Duplicate `.env.local.example` (if present) and rename it to `.env.local`.
3. Add your backend API URL (typically `NEXT_PUBLIC_API_URL=http://localhost:8000/api/v1`).

### 3. Start the Infrastructure (Zitadel & Database)
If you are running Zitadel locally via Docker Compose, boot your containers first so the backend can establish a connection:
```bash
# Navigate to your Zitadel docker-compose directory
docker compose up -d
```
Wait about 30-60 seconds for the database and identity engine to fully initialize.

### 4. Boot the Go Backend
Open a new terminal session and start the Fiber API gateway:
```bash 
# From the root directory (or /backend)
go mod download
go run backend/cmd/server/main.go
```
The backend should now be listening on port 8000.

### 5. Start the Next.js Frontend
Open another terminal session to launch the client interface:
```bash 
cd frontend
npm install
npm run dev
```
The frontend will compile via Turbopack and become available at http://localhost:3000.


## 🛡️ Troubleshooting & Developer Notes

1. **"Could not create session for user"** (Zitadel Login Error)
If you frequently restart your local Docker containers, your browser may hold onto stale authentication cookies linked to a destroyed database state.

* The Fix: Open your browser's Developer Tools (F12) -> Application -> Cookies -> Delete `fingerprintId` and `sessions` for `localhost:8080`.

2. Invalid `requestId` during local testing
If you refresh a Zitadel login screen after restarting the server, the URL will contain an old requestId that no longer exists, causing an instant failure.

* The Fix: Clear the URL parameters and navigate directly back to http://localhost:8080/ui/console to initiate a fresh auth flow.

3. **Hydration Mismatches (Frontend)**
The application uses `<body suppressHydrationWarning>` to prevent React crashes caused by browser extensions (like color pickers or password managers) injecting attributes into the DOM before the initial render.