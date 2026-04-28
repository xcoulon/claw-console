## Context

This is a greenfield UI project for Claw Console. There is no existing frontend codebase. We need to scaffold a new React application using the PatternFly design system to provide a consistent, accessible UI foundation. The initial scope is limited to the application shell and a single configuration form.

## Goals / Non-Goals

**Goals:**
- Create a new React application with PatternFly components
- Implement the main application layout using PatternFly Page component
- Build a functional configuration form with validation
- Establish project structure and build tooling for future development

**Non-Goals:**
- Backend API integration (form submission will be handled client-side for now)
- User authentication or authorization
- Advanced state management (Redux, Zustand, etc.)
- Data persistence or API calls
- Multi-page routing beyond the Configuration page

## Decisions

### Build Tool: Vite
Use Vite as the build tool and development server.

**Rationale:**
- Fast HMR and development experience
- Modern ESM-based builds
- Excellent React support via @vitejs/plugin-react
- Simpler configuration than Webpack-based tools
- PatternFly works well with Vite

**Alternatives considered:**
- Create React App: Deprecated and no longer maintained
- Next.js: Overkill for a simple SPA without SSR requirements

### PatternFly Version: Latest (v6)
Use PatternFly v6 (latest stable) and @patternfly/react-core.

**Rationale:**
- Most recent features and improvements
- Active maintenance and community support
- Better accessibility and design patterns

### Form Handling: PatternFly Form Components
Use PatternFly's built-in Form components (Form, FormGroup, TextInput, Button) with React state for form management.

**Rationale:**
- Consistent with PatternFly design system
- Built-in validation and error display patterns
- No need for external form libraries (Formik, React Hook Form) for this simple form
- Keeps dependencies minimal

**Alternatives considered:**
- React Hook Form: Would add dependency for minimal benefit given simple form needs
- Formik: Similar to React Hook Form, unnecessary for this scope

### Project Structure
The UI code will be located in a `ui/` folder at the repository root:

```
ui/
├── public/          # Static assets
├── src/
│   ├── components/  # React components
│   │   ├── AppShell.tsx
│   │   └── ConfigurationForm.tsx
│   ├── App.tsx      # Root component
│   ├── main.tsx     # Entry point
│   └── index.css    # Global styles
├── package.json
├── vite.config.ts
└── tsconfig.json
```

**Rationale:**
- Separates frontend code from backend/Go code in the repository
- Simple structure for initial scope
- Components organized by feature
- TypeScript for type safety

### TypeScript
Use TypeScript for type safety and better developer experience.

**Rationale:**
- PatternFly has excellent TypeScript support
- Catches errors at build time
- Better IDE autocomplete and refactoring
- Industry standard for React projects

### Navigation: No Router Initially
Implement navigation state using React state, without a routing library.

**Rationale:**
- Only one page (Configuration) for this initial version
- Avoids adding React Router dependency prematurely
- Can add routing later when multiple pages are needed

**Alternatives considered:**
- React Router: Not needed for single-page initial scope

## Risks / Trade-offs

**[Risk] PatternFly learning curve for developers unfamiliar with the design system**
→ **Mitigation**: PatternFly has excellent documentation at patternfly.org. Use component examples and patterns from their docs. The initial scope is intentionally small to learn the basics.

**[Risk] Form submission has no backend**
→ **Mitigation**: This is intentional for the initial scope. Form will validate and capture data, but submission will be a no-op or console log. Backend integration will be added in a future change.

**[Risk] Vite configuration may need adjustments for PatternFly**
→ **Mitigation**: PatternFly's documentation includes Vite setup examples. We'll follow their recommended configuration.

**[Trade-off] No state management library**
→ For this simple form, React's useState is sufficient. We accept that if the application grows significantly, we may need to refactor to add Redux, Zustand, or similar. This is acceptable given the current scope.

## Migration Plan

N/A - This is a new project with no existing system to migrate from.

## Documentation

The `ui/` folder will include two key documentation files:

### README.md
User-facing documentation for developers working on the UI:
- Project overview and purpose
- Prerequisites (Node.js version, npm/yarn)
- Installation instructions (`npm install`)
- Development commands (`npm run dev`, `npm run build`)
- Project structure overview
- Technology stack (React, TypeScript, Vite, PatternFly)

### CLAUDE.md
AI assistant context for working with the codebase:
- UI architecture and design principles
- PatternFly usage patterns and conventions
- Component organization and structure
- Form handling approach
- State management strategy
- Key design decisions from this document
- Code style and conventions
- How to add new pages/features in the future

## Open Questions

1. **Form submission behavior**: Should the Submit button log to console, show a success message, or be disabled until backend is ready?
   - *Recommendation*: Log to console and show a toast notification confirming the values were captured. This validates the form works without backend dependency.

2. **Deployment strategy**: Where will the frontend be hosted?
   - *Recommendation*: Address in a future change when backend integration is planned. For now, local development server is sufficient.
