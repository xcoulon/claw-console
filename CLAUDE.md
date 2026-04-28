# Claw Console - Architecture & Design

This document provides context for AI assistants working with the Claw Console codebase.

## Project Overview

Claw Console is a web application for managing Claw instance provisioning in Kubernetes. It consists of:

- **Backend**: Go HTTP API server that handles Claw configuration requests and manages Kubernetes resources (Secrets and Claw Custom Resources)
- **Frontend**: React-based web UI built with PatternFly design system, providing a user-friendly configuration interface

The application runs in a Kubernetes cluster, receives user Claw configuration requests with API keys, creates necessary Kubernetes resources (Secrets for API keys and Claw CRs for workspace provisioning), and tracks provisioning status.

## Architecture

### Backend (Go Server)

#### Technology Stack

- **Go 1.25.9**: Modern Go with latest language features
- **Echo v5**: High-performance HTTP web framework
- **Cobra**: CLI framework for command structure
- **controller-runtime**: Kubernetes client library for interacting with CRDs
- **Claw Operator**: Custom Resource Definition for workspace provisioning

#### Application Structure

```
cmd/
  main.go                    - Entry point with Cobra CLI setup
internal/
  handlers/
    configuration.go         - HTTP request handlers for Claw configuration and status endpoints
    configuration_test.go
  k8s/
    client.go                - Kubernetes client wrapper with CRD schema support
    resources.go             - CRUD operations for Secrets and Claw CRs
    resources_test.go
  models/
    signup.go                - Request/response models for API
  tracking/
    signup.go                - In-memory tracking of configuration requests
    signup_test.go
  logger/
    logger.go                - Structured JSON logging configuration
```

#### Key Components

**Main Server (`cmd/main.go`)**
- Cobra-based CLI with `serve` command
- Initializes structured JSON logger
- Reads `NAMESPACE` environment variable (required)
- Creates Kubernetes in-cluster client
- Sets up Echo HTTP server with:
  - CORS middleware (development only)
  - Request logging middleware
  - API routes: `POST /api/claw`, `GET /api/claw/:id/status`
  - Health check: `GET /health`
  - Static file serving for React UI from `ui/dist`
- Graceful shutdown with signal handling

**Configuration Handler (`internal/handlers/configuration.go`)**
- `HandleClaw`: Processes Claw configuration requests
  - Validates API key (non-empty check)
  - Creates/ensures Kubernetes Secret exists in target namespace
  - Creates/ensures Claw CR exists in target namespace
  - Returns configuration ID for status tracking
- `HandleStatus`: Returns provisioning status
  - Retrieves Claw CR status from Kubernetes
  - Returns status (pending/provisioning/completed/failed) and URL when available

**Kubernetes Client (`internal/k8s/client.go` + `resources.go`)**
- Wraps controller-runtime client with Claw CRD schema
- Uses in-cluster configuration (service account credentials)
- Operations:
  - `EnsureSecret`: Creates Secret with API key (idempotent - ignores AlreadyExists errors)
  - `EnsureClaw`: Creates Claw CR instance (idempotent - ignores AlreadyExists errors)
  - `GetClawStatus`: Reads Claw CR status and extracts provisioning state and URL

**Tracking (`internal/tracking/signup.go`)**
- In-memory store mapping configuration IDs to namespace
- `ReconstructSignup`: Creates tracking entry from namespace
- `GetSignupStatus`: Retrieves configuration metadata by ID
- Note: In-memory only - does not persist across restarts

**Models (`internal/models/signup.go`)**
- `ClawRequest`: `{ apiKey: string }`
- `ClawResponse`: `{ signupId: string, message: string, status: string }`
- `StatusResponse`: `{ signupId: string, status: string, message: string, url?: string }`
- `ErrorResponse`: `{ error: string, status: string }`

#### API Endpoints

- `POST /api/claw` - Submit API key, provision workspace
  - Request: `{ "apiKey": "..." }`
  - Response (202): `{ "signupId": "...", "message": "...", "status": "accepted" }`
  - Errors: 400 (invalid/empty API key), 500 (provisioning failure)

- `GET /api/claw/:id/status` - Check provisioning status
  - Response (202): `{ "signupId": "...", "status": "provisioning", "message": "..." }` (in progress)
  - Response (200): `{ "signupId": "...", "status": "completed", "message": "...", "url": "..." }` (completed)
  - Response (500): `{ "signupId": "...", "status": "failed", "message": "..." }` (failed)
  - Errors: 400 (missing ID), 404 (not found)

- `GET /health` - Health check
  - Response (200): `{ "status": "ok" }`

#### Environment Variables

- `NAMESPACE` (required): Kubernetes namespace for resource creation
- `ENV` (optional): Set to "development" to enable CORS for localhost:5173/5174
- `PORT` (optional): Override via `--port` flag (default: 8080)

#### Deployment Model

- Runs in Kubernetes cluster with in-cluster config
- Requires service account with permissions to:
  - Create/get Secrets in target namespace
  - Create/get/list/watch Claw CRs in target namespace
- Serves static React UI from `ui/dist` directory
- Production: Single binary with embedded UI assets
- Development: CORS-enabled backend, separate Vite dev server for UI

#### Error Handling

- Structured logging with slog (JSON format)
- HTTP error responses with `ErrorResponse` model
- Kubernetes errors logged with context (namespace, resource type)
- Graceful shutdown with 10-second timeout
- Idempotent operations (ignores AlreadyExists errors)

### Frontend (React UI)

#### Technology Stack

- **React 18**: UI framework with hooks-based component model
- **TypeScript**: Strict mode enabled for maximum type safety
- **Vite**: Build tool providing fast HMR and optimized production builds
- **PatternFly v6**: Enterprise-grade design system with accessible, consistent components

#### Build Tool: Vite

Vite was chosen over Create React App (deprecated) or Next.js (overkill for a simple SPA) for:
- Fast development server with HMR
- Modern ESM-based builds
- Simple configuration
- Excellent React and TypeScript support

#### Design System: PatternFly

All UI components use PatternFly React components (`@patternfly/react-core`). This ensures:
- Consistent, professional appearance
- Built-in accessibility (WCAG compliance)
- Responsive design out of the box
- Well-documented component API

**Important**: Always use PatternFly components rather than creating custom equivalents. Check the [PatternFly documentation](https://www.patternfly.org/components) before implementing new features.

#### Layout Pattern: Page with Vertical Navigation

The application follows PatternFly's [Page with Vertical Navigation](https://www.patternfly.org/components/page/design-guidelines#page-with-vertical-navigation) pattern:

1. **Masthead** - Top header spanning full width with Red Hat logo
2. **Vertical Navigation** - Left sidebar with navigation items
3. **Page Header** - Section with page title
4. **Body Section** - Main content area

This pattern provides:
- Consistent navigation across the application
- Responsive sidebar (collapses on mobile with hamburger menu)
- Vertical expansion of content areas
- Professional enterprise appearance

### Integration: Backend + Frontend

#### Development Mode

- **Frontend**: Vite dev server on port 5173 (hot reload)
- **Backend**: Go server on port 8080 with CORS enabled for localhost:5173/5174
- API calls from frontend to `http://localhost:8080/api/*`

#### Production Mode

- **Build**: `cd ui && npm run build` produces static assets in `ui/dist/`
- **Server**: Go binary serves static files and API endpoints on single port
- Routes:
  - `/api/*` - API endpoints (handled by Go)
  - `/assets/*` - Static assets (served from `ui/dist/assets`)
  - `/` and `/*` - React SPA (serves `ui/dist/index.html`)

#### API Integration

Frontend makes HTTP requests to backend:
- `POST /api/claw` - Submit configuration form
- `GET /api/claw/:id/status` - Poll provisioning status

Backend returns JSON responses matching models in `internal/models/signup.go`.

## Component Structure (UI)

### App.tsx

The root component. Minimal - simply renders `AppShell`. No logic should live here.

### AppShell.tsx

Main application shell using PatternFly's `Page` component following the vertical navigation pattern.

**Responsible for:**
- Application layout (masthead, sidebar, page header, body)
- Navigation state management
- Rendering the appropriate page based on navigation
- Responsive sidebar behavior

**PatternFly Components Used**:
- `Page`: Main layout container with `isContentFilled` and `isManagedSidebar`
  - `isContentFilled={true}`: Enables filled page sections to expand vertically
  - `isManagedSidebar={true}`: Enables automatic responsive sidebar behavior
- `Masthead`: Top header with branding and toggle button
  - `MastheadMain`: Main content area of masthead
  - `MastheadBrand`: Application branding with Red Hat logo
  - `MastheadToggle`: Container for hamburger menu toggle
  - `PageToggleButton`: Hamburger button to collapse/expand sidebar on mobile
- `PageSidebar`: Collapsible navigation sidebar
  - `PageSidebarBody`: Content area of sidebar
- `PageSection`: Content sections (page header and body)
  - Page header: Contains the page title
  - Body section: Contains the main content with `isFilled` prop
- `Nav`, `NavList`, `NavItem`: Navigation menu components
- `Title`: Page heading component

**State Management**: Uses React `useState` to track current page (`currentPage`). For now, only "configuration" page exists.

**Key Props**:
- `isFilled` on body PageSection: Expands to fill available vertical space
- `isManagedSidebar` on Page: Enables automatic responsive sidebar collapse
- `isContentFilled` on Page: Allows page sections to use filled behavior

### ConfigurationForm.tsx

Configuration form component with validation. Handles:
- Form state for namespace and API key inputs
- Client-side validation (required field checks)
- Form submission with console logging and success feedback
- Constrained width (600px max) for optimal readability

**PatternFly Components Used**:
- `Form`: Form container with submit handling
- `FormGroup`: Labeled input groups
- `TextInput`: Text input fields (including password type)
- `Button`: Submit button
- `Alert`: Success notification after submission
  - `AlertActionCloseButton`: Dismiss button for alert

**Form Handling**: Uses React hooks (`useState`) for form state. No external form library (Formik, React Hook Form) is needed for this simple use case.

**Validation Strategy**:
- Client-side only (no backend yet)
- Required field validation on submit
- PatternFly's built-in validation states (`validated` prop) for visual feedback
- Inline error messages displayed below invalid fields

**Layout Strategy**:
- Wrapped in div with `maxWidth: '600px'`
- Prevents form from spanning entire page width on large screens
- Remains responsive on smaller screens
- Improves readability and usability

## Layout & Styling

### Full-Width Application

The application uses the full browser window width:
- `index.css` provides minimal global styles
- Root element: `width: 100%` and `min-height: 100vh`
- PatternFly Page component controls the layout
- Content can expand vertically beyond viewport (scrollable)

**Global CSS (`index.css`)**:
```css
html, body {
  margin: 0;
  padding: 0;
  min-height: 100vh;
}

#root {
  min-height: 100vh;
  width: 100%;
  display: flex;
  flex-direction: column;
}
```

**Why this approach**:
- Allows PatternFly to control layout completely
- Ensures full-width masthead and sidebar
- Enables vertical scrolling when content exceeds viewport
- No artificial width constraints

### Filled Page Sections

The body section uses PatternFly's filled page section behavior:
```tsx
<PageSection isFilled>
  {/* content */}
</PageSection>
```

**What this does**:
- Section expands to fill available vertical space in viewport
- Creates balanced layout even with minimal content
- Uses flexbox to grow and take remaining space
- Follows PatternFly's design pattern for content-heavy pages

### Responsive Sidebar

- Sidebar automatically collapses on narrow viewports (managed by PatternFly)
- Hamburger menu toggle button appears in masthead on mobile
- No custom media queries needed - PatternFly handles responsiveness

### PatternFly CSS Import

PatternFly CSS is imported in `main.tsx` **before** local styles:
```typescript
import '@patternfly/react-core/dist/styles/base.css'
import './index.css'
```

This ensures PatternFly styles take precedence and components render correctly.

## State Management

**Current**: Plain React `useState` hooks in individual components.

**Future**: If the application grows significantly, consider Redux or Zustand. For now, local state is sufficient.

## Routing

**Current**: No routing library. Navigation state managed with `useState` in `AppShell`.

**Why**: Only one page exists in this initial version. Adding React Router would be premature.

**Future**: When multiple pages are added, integrate React Router and replace the `currentPage` state with route-based navigation.

## TypeScript Configuration

Strict mode is enabled (`strict: true` in `tsconfig.app.json`). This catches errors at build time and improves IDE experience.

**Important**: 
- Do not use `any` types
- Use `type` keyword for type-only imports with `verbatimModuleSyntax`
- Reference PatternFly's type exports for component props

## Form Submission Behavior

Currently, the submit button:
1. Validates required fields
2. Logs form values to console
3. Shows a success Alert with masked API key

**Future**: Will integrate with backend API to persist configuration.

## Adding New Features

### Adding a New Page

1. Create component in `ui/src/components/`
2. Add navigation item in `AppShell.tsx` sidebar NavList
3. Add conditional rendering in `AppShell.tsx` page header (update Title)
4. Add conditional rendering in `AppShell.tsx` body section
5. Consider adding React Router when 3+ pages exist

Example:
```tsx
// In Sidebar Nav
<NavItem
  itemId="new-page"
  isActive={currentPage === 'new-page'}
  onClick={() => setCurrentPage('new-page')}
>
  New Page
</NavItem>

// In Page Header
<Title headingLevel="h1" size="2xl">
  {currentPage === 'configuration' && 'Configuration'}
  {currentPage === 'new-page' && 'New Page'}
</Title>

// In Body Section
<PageSection isFilled>
  {currentPage === 'configuration' && <ConfigurationForm />}
  {currentPage === 'new-page' && <NewPageComponent />}
</PageSection>
```

### Adding Form Fields

1. Add state variable with `useState`
2. Add validation logic in submit handler
3. Use PatternFly `FormGroup` + `TextInput` (or appropriate input component)
4. Display inline error messages below invalid fields

### Adding Backend API Endpoints

1. Define request/response models in `internal/models/`
2. Create handler function in `internal/handlers/`
3. Register route in `cmd/main.go` using Echo router
4. Add Kubernetes operations in `internal/k8s/resources.go` if needed
5. Write tests in `*_test.go` files

### Using PatternFly Components

Always check [PatternFly documentation](https://www.patternfly.org/) for:
- Component API and props
- Usage examples
- Accessibility guidelines
- Design patterns

**Critical**: PatternFly v6 may have different prop names than older versions. Always verify against v6 documentation.

## Code Conventions

### Frontend (TypeScript/React)

- **File naming**: PascalCase for components (`AppShell.tsx`)
- **Export style**: Named exports for components (`export const AppShell = ...`)
- **Event handlers**: Use arrow functions, prefix with `handle` (`handleSubmit`)
- **Component style**: Functional components with hooks (no class components)
- **Props**: Define inline interfaces for component props (when needed)
- **Type imports**: Use `type` keyword for type-only imports

### Backend (Go)

- **Package naming**: Lowercase, single word (`handlers`, `models`, `k8s`)
- **File naming**: Lowercase with underscores for tests (`configuration_test.go`)
- **Error handling**: Wrap errors with context using `fmt.Errorf` with `%w`
- **Logging**: Use structured logging with slog (JSON format)
- **Testing**: Table-driven tests with subtests
- **Exports**: Capitalize for exported types/functions, lowercase for internal

## Common Patterns

### Frontend: Form Validation

```typescript
const [value, setValue] = useState('');
const [error, setError] = useState('');

const handleSubmit = (event: FormEvent) => {
  event.preventDefault();
  setError('');
  
  if (!value.trim()) {
    setError('Field is required');
    return;
  }
  
  // Process form...
};
```

### Frontend: PatternFly Input with Inline Error

```typescript
<FormGroup
  label="Field Name"
  isRequired
  fieldId="fieldId"
>
  <TextInput
    isRequired
    type="text"
    id="fieldId"
    value={value}
    onChange={(_event, val) => setValue(val)}
    validated={error ? 'error' : 'default'}
  />
  {error && (
    <div style={{ 
      color: 'var(--pf-v6-global--danger-color--100)', 
      fontSize: '0.875rem', 
      marginTop: '0.25rem' 
    }}>
      {error}
    </div>
  )}
</FormGroup>
```

### Frontend: Constrained Content Width

When content shouldn't span full width (e.g., forms, cards):
```typescript
<div style={{ maxWidth: '600px' }}>
  {/* content */}
</div>
```

### Backend: Idempotent Kubernetes Operations

```go
func (c *Client) EnsureSecret(ctx context.Context, namespace, apiKey string) error {
    secret := &corev1.Secret{...}
    
    if err := c.Create(ctx, secret); err != nil {
        if apierrors.IsAlreadyExists(err) {
            slog.Info("secret already exists, skipping creation")
            return nil // Idempotent - not an error
        }
        return fmt.Errorf("failed to create secret: %w", err)
    }
    
    return nil
}
```

### Backend: Structured Logging

```go
slog.Info("resource created", "namespace", namespace, "name", name)
slog.Error("operation failed", "error", err, "context", value)
```

## Testing

### Frontend Testing

Manual testing checklist for new features:
1. Start dev server: `cd ui && npm run dev`
2. Test functionality in browser at `http://localhost:5173/`
3. Test responsive behavior (resize browser, check mobile view)
4. Test sidebar collapse/expand with hamburger menu
5. Check browser console for errors
6. Verify TypeScript compilation: `npm run build`

No automated tests exist yet. Consider adding Vitest + React Testing Library in the future.

### Backend Testing

Run tests:
```bash
go test ./...
go test -v ./internal/handlers  # Verbose output
go test -race ./...             # Race detector
```

Test patterns:
- Table-driven tests with subtests
- Mock Kubernetes client for handler tests
- Test both success and error paths
- Verify idempotent behavior

## Common Pitfalls

### Frontend

1. **Don't constrain root width**: PatternFly Page needs full width to work correctly
2. **Import order matters**: PatternFly CSS must load before local CSS
3. **Use type imports**: `import { type FormEvent } from 'react'` with strict TypeScript
4. **Check PatternFly v6 docs**: Prop names may differ from older versions
5. **Don't override PatternFly styles unnecessarily**: Use component props and variants first

### Backend

1. **Don't forget NAMESPACE env var**: Required for resource creation, will exit if missing
2. **Use in-cluster config**: Client expects to run in Kubernetes with service account
3. **Handle AlreadyExists**: Kubernetes Create operations should be idempotent
4. **Structured logging**: Use slog with field-value pairs, not plain strings
5. **Graceful shutdown**: Always handle signals for clean shutdown

## Future Enhancements

Documented for future reference:

### Frontend
- User authentication and authorization
- React Router for multi-page navigation
- State management library (Redux, Zustand) as app grows
- Automated testing (Vitest + React Testing Library)
- Error boundary for runtime error handling
- Loading states and error states for async operations
- Additional configuration pages and settings
- Real-time status updates (WebSocket or polling)

### Backend
- Persistent tracking store (database or ConfigMap)
- Authentication and authorization middleware
- Rate limiting for configuration endpoint
- Metrics and observability (Prometheus)
- OpenAPI/Swagger documentation
- Batch operations support
- Webhook notifications for provisioning events
- Multi-namespace support

## Key Design Decisions

### Why Echo v5?
- High performance HTTP router
- Middleware ecosystem (CORS, logging, recovery)
- Simple API with minimal magic
- Good balance between features and simplicity

### Why controller-runtime client?
- Native support for Custom Resource Definitions
- Consistent with Kubernetes operator patterns
- Better type safety than client-go dynamic client
- Familiar to Kubernetes ecosystem developers

### Why in-memory tracking?
- Simple for MVP with single replica
- No external dependencies (database, Redis)
- Fast lookups for status queries
- Future: Migrate to persistent store for HA deployments

### Why Vite over Next.js?
- Simple SPA doesn't need SSR/SSG
- Faster dev server with instant HMR
- Smaller bundle size
- Backend already serves API, no need for Next.js API routes

### Why PatternFly v6?
- Enterprise-grade design system
- Built-in accessibility compliance
- Red Hat branding alignment
- Comprehensive component library
- Responsive patterns out of the box
