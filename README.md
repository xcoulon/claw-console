# Claw Console

Web-based configuration interface for Claw with React frontend and Golang backend.

## Architecture

- **Frontend**: React 18 + TypeScript + PatternFly v6 + Vite
- **Backend**: Golang + Echo framework + Kubernetes client-go

## Local Development

### Prerequisites

- Go 1.21+
- Node.js 18+
- Access to a Kubernetes cluster (for backend)

### Environment Variables

The backend requires the following environment variable:

- **`NAMESPACE`** (required): Kubernetes namespace where Claw resources will be created
- **`ENV`** (optional): Set to `development` to enable CORS for local frontend
- **`PORT`** (optional): Server port (default: 8080)

### Setup

1. **Copy the example environment file:**
   ```bash
   cp .env.example .env
   ```

2. **Edit `.env` and set the required `NAMESPACE` variable:**
   ```bash
   NAMESPACE=your-namespace
   ENV=development
   ```

3. **Install frontend dependencies:**
   ```bash
   cd ui
   npm install
   ```

4. **Build the frontend:**
   ```bash
   npm run build
   cd ..
   ```

5. **Run the backend:**
   ```bash
   # Load environment variables
   export $(cat .env | xargs)
   
   # Run the server
   go run cmd/main.go serve
   ```

6. **Access the application:**
   - Open http://localhost:8080 in your browser

### Development Mode

For frontend development with hot reload:

1. **Start the frontend dev server:**
   ```bash
   cd ui
   npm run dev
   ```

2. **Start the backend (in another terminal):**
   ```bash
   export $(cat .env | xargs)
   go run cmd/main.go serve
   ```

3. **Access the frontend:**
   - Frontend dev server: http://localhost:5173
   - Backend API: http://localhost:8080

## Configuration Form

The configuration form accepts:
- **Gemini API Key**: API key for Gemini integration

The namespace is automatically determined from the `NAMESPACE` environment variable and is no longer a user input field.
