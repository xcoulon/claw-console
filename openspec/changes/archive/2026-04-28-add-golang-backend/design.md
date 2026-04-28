## Context

The claw-console project currently consists only of a React frontend (PatternFly + Vite). To build a complete application with server-side capabilities, we need to add a Golang backend. The claw-console project already has a proven backend structure that can be imported and adapted for claw-console's needs.

**Current State:**
- claw-console: React frontend only
- claw-console: Full application with Golang backend (cmd/, internal/, build infrastructure)

**Constraints:**
- Backend code must be copied (not linked) to maintain independent evolution
- Go module path will need to reflect claw-console's repository
- Build infrastructure should work in both local development and containerized environments

## Goals / Non-Goals

**Goals:**
- Import working Golang backend structure from claw-console
- Establish foundation for backend API development
- Enable containerized builds and deployment
- Maintain compatibility with existing frontend

**Non-Goals:**
- Modifying or improving the imported backend code (copy as-is)
- Implementing frontend-backend integration in this change
- Changing the frontend build process
- Migrating or adapting existing claw-console business logic

## Decisions

### Copy Approach: Direct File Copy vs. Git Subtree/Submodule
**Decision:** Direct file copy from `../claw-console`

**Rationale:** 
- Allows claw-console backend to evolve independently without coupling to claw-console changes
- Simpler for contributors (no git submodule complexity)
- Clear ownership and modification history in claw-console repository

**Alternatives Considered:**
- Git subtree: More complex, creates long-term dependency tracking overhead
- Git submodule: Adds complexity for contributors, couples version updates

### Files to Import
**Decision:** Copy the following from claw-console:
- `cmd/` - Application entry points
- `internal/` - Backend packages and business logic
- `go.mod`, `go.sum` - Go module definition and dependencies
- `Containerfile` - Container build instructions
- `Makefile` - Build automation

**Rationale:**
- `cmd/` and `internal/` provide complete backend structure following Go best practices
- `go.mod`/`go.sum` ensure exact dependency versions are preserved
- `Containerfile` and `Makefile` enable immediate build capability

**Alternatives Considered:**
- Selective copy of only needed packages: Would require deep analysis, risk missing dependencies
- Creating new structure from scratch: Reinvents working patterns, slower

### Go Module Path
**Decision:** Update module path in `go.mod` to `github.com/xcoulon/claw-console`

**Rationale:**
- Reflects actual repository location
- Prevents import path conflicts with claw-console
- Standard Go practice for module identity

## Risks / Trade-offs

**[Risk]** Imported code may reference claw-console-specific dependencies or configurations
→ **Mitigation:** Review and test builds after import, update imports if needed

**[Risk]** Go module dependencies may conflict with future needs or have security issues
→ **Mitigation:** Dependencies come from working claw-console project; can be updated in follow-up changes

**[Risk]** Containerfile may assume claw-console directory structure
→ **Mitigation:** Verify container build works, adjust paths if needed

**[Trade-off]** Code duplication vs. shared library
- Choosing duplication for independence, accepting that bug fixes won't automatically sync between projects
- Benefits: simpler, independent evolution; Costs: manual porting of improvements

## Migration Plan

1. Copy directories and files from `../claw-console` to claw-console root
2. Update `go.mod` module path to `github.com/xcoulon/claw-console`
3. Update import statements in `.go` files from claw-console paths to claw-console paths
4. Verify Go build succeeds: `go build ./cmd/...`
5. Verify container build succeeds: `make container-build` or similar
6. Test that Makefile targets work in new context

**Rollback Strategy:**
- If issues found, simply delete copied files and directories
- No schema changes or migrations involved
- Frontend remains unaffected
