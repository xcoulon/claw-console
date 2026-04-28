# Claw Console UI

A web-based console for Claw configuration management, built with React, TypeScript, and PatternFly.

## Overview

Claw Console provides a user-friendly interface for managing Claw configuration settings. The initial version includes a configuration form for essential settings like Namespace and Gemini API Key.

The UI follows PatternFly's Page with Vertical Navigation pattern, providing a responsive, accessible, and consistent user experience.

## Technology Stack

- **React 18** - UI framework
- **TypeScript** - Type-safe JavaScript
- **Vite** - Build tool and dev server
- **PatternFly v6** - Design system and UI components

## Prerequisites

- Node.js 18.x or higher
- npm 9.x or higher

## Getting Started

### Installation

```bash
npm install
```

### Development

Start the development server with hot module replacement:

```bash
npm run dev
```

The application will be available at `http://localhost:5173/`

### Build

Create a production build:

```bash
npm run build
```

The built files will be in the `dist/` directory.

### Preview Production Build

Preview the production build locally:

```bash
npm run preview
```

### Linting

Run ESLint to check code quality:

```bash
npm run lint
```

## Project Structure

```
ui/
├── public/          # Static assets
├── src/
│   ├── components/  # React components
│   │   ├── AppShell.tsx           # Main app layout with PatternFly Page
│   │   └── ConfigurationForm.tsx  # Configuration form component
│   ├── App.tsx      # Root component
│   ├── main.tsx     # Application entry point
│   └── index.css    # Minimal global styles for full-width layout
├── package.json
├── vite.config.ts
└── tsconfig.json
```

## Features

### Application Shell

The application follows PatternFly's [Page with Vertical Navigation](https://www.patternfly.org/components/page/design-guidelines#page-with-vertical-navigation) pattern:

- **Masthead**: Top header with "DevSandbox - Claw Console" branding and hamburger menu toggle
- **Vertical Navigation**: Collapsible sidebar with navigation items
  - Managed sidebar with responsive behavior
  - Hamburger menu on mobile/narrow viewports
- **Page Header**: Section with page title
- **Body Section**: Main content area that fills available vertical space

### Configuration Form

- Namespace input field
- Gemini API Key input field (password-masked)
- Client-side validation for required fields
- Inline error messages
- Success notification on submission
- Constrained width (600px max) for better readability

## Architecture & Design Decisions

### Full-Width Layout

- The application uses the full browser window width
- Root element expands to fill viewport (`min-height: 100vh`)
- Allows vertical scrolling when content exceeds viewport height

### Responsive Sidebar

- Sidebar is managed by PatternFly (`isManagedSidebar={true}`)
- Automatically collapses on narrow viewports
- Hamburger menu toggle for mobile devices

### Filled Page Sections

- Body section uses `isFilled` to expand vertically
- Content fills available space rather than compressing
- Creates balanced layout across different viewport sizes

### Form Layout

- Form constrained to 600px width for optimal readability
- Prevents form from spanning entire page width on large screens
- Remains responsive on smaller screens

## Development Notes

- PatternFly CSS is imported in `main.tsx` before local styles
- TypeScript strict mode is enabled for maximum type safety
- All UI components use PatternFly React components for consistency
- Form state is managed with React hooks (`useState`)
- No routing library is used (single page for now)
- Global CSS is minimal to allow PatternFly to control layout

## Future Enhancements

Potential features for future versions:
- Backend API integration for configuration persistence
- User authentication and authorization
- Multiple pages/routes with React Router
- State management library (Redux, Zustand) as complexity grows
- Additional configuration options and settings pages
- Configuration export/import functionality
