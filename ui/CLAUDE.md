# Claw Console UI - Architecture & Design

This document provides context for AI assistants working with the Claw Console UI codebase.

## Project Overview

Claw Console is a web-based configuration interface built with React, TypeScript, and the PatternFly design system. The application provides a user-friendly way to manage Claw configuration settings.

The UI follows PatternFly's **Page with Vertical Navigation** pattern, which provides a responsive, enterprise-grade layout with masthead, sidebar navigation, and content sections.

## Architecture

### Technology Stack

- **React 18**: UI framework with hooks-based component model
- **TypeScript**: Strict mode enabled for maximum type safety
- **Vite**: Build tool providing fast HMR and optimized production builds
- **PatternFly v6**: Enterprise-grade design system with accessible, consistent components

### Build Tool: Vite

Vite was chosen over Create React App (deprecated) or Next.js (overkill for a simple SPA) for:
- Fast development server with HMR
- Modern ESM-based builds
- Simple configuration
- Excellent React and TypeScript support

### Design System: PatternFly

All UI components use PatternFly React components (`@patternfly/react-core`). This ensures:
- Consistent, professional appearance
- Built-in accessibility (WCAG compliance)
- Responsive design out of the box
- Well-documented component API

**Important**: Always use PatternFly components rather than creating custom equivalents. Check the [PatternFly documentation](https://www.patternfly.org/components) before implementing new features.

### Layout Pattern: Page with Vertical Navigation

The application follows PatternFly's [Page with Vertical Navigation](https://www.patternfly.org/components/page/design-guidelines#page-with-vertical-navigation) pattern:

1. **Masthead** - Top header spanning full width
2. **Vertical Navigation** - Left sidebar with navigation items
3. **Page Header** - Section with page title
4. **Body Section** - Main content area

This pattern provides:
- Consistent navigation across the application
- Responsive sidebar (collapses on mobile with hamburger menu)
- Vertical expansion of content areas
- Professional enterprise appearance

## Component Structure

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
  - `MastheadBrand`: Application branding ("DevSandbox - Claw Console")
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

1. Create component in `src/components/`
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

### Using PatternFly Components

Always check [PatternFly documentation](https://www.patternfly.org/) for:
- Component API and props
- Usage examples
- Accessibility guidelines
- Design patterns

**Critical**: PatternFly v6 may have different prop names than older versions. Always verify against v6 documentation.

## Code Conventions

- **File naming**: PascalCase for components (`AppShell.tsx`)
- **Export style**: Named exports for components (`export const AppShell = ...`)
- **Event handlers**: Use arrow functions, prefix with `handle` (`handleSubmit`)
- **Component style**: Functional components with hooks (no class components)
- **Props**: Define inline interfaces for component props (when needed)
- **Type imports**: Use `type` keyword for type-only imports

## Common Patterns

### Form Validation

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

### PatternFly Input with Inline Error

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

### Constrained Content Width

When content shouldn't span full width (e.g., forms, cards):
```typescript
<div style={{ maxWidth: '600px' }}>
  {/* content */}
</div>
```

## Testing Notes

Manual testing checklist for new features:
1. Start dev server: `npm run dev`
2. Test functionality in browser at `http://localhost:5173/`
3. Test responsive behavior (resize browser, check mobile view)
4. Test sidebar collapse/expand with hamburger menu
5. Check browser console for errors
6. Verify TypeScript compilation: `npm run build`

No automated tests exist yet. Consider adding Vitest + React Testing Library in the future.

## Common Pitfalls

1. **Don't constrain root width**: PatternFly Page needs full width to work correctly
2. **Import order matters**: PatternFly CSS must load before local CSS
3. **Use type imports**: `import { type FormEvent } from 'react'` with strict TypeScript
4. **Check PatternFly v6 docs**: Prop names may differ from older versions
5. **Don't override PatternFly styles unnecessarily**: Use component props and variants first

## Future Enhancements

Documented for future reference:
- Backend API integration for configuration persistence
- User authentication and authorization
- React Router for multi-page navigation
- State management library (Redux, Zustand) as app grows
- Automated testing (Vitest + React Testing Library)
- Error boundary for runtime error handling
- Loading states and error states for async operations
- Additional configuration pages and settings

## Key Design Decisions

Refer to `openspec/changes/claw-console-ui/design.md` in the parent repository for detailed design decisions including:
- Why Vite over other build tools
- Why PatternFly v6
- Form handling approach
- Project structure rationale
- Trade-offs and risks
