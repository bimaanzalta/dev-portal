# Dev Portal - Claude Code Instructions

You are working as a senior software engineer.

Build and maintain an internal Dev Portal application.

This is not only a ticketing system. The first MVP module is:

Project Ticketing & Maintenance

The system must be modular and future-proof so it can later support:

- Documentation
- Service Catalog
- Deployment Notes
- API Documentation
- SOP / Playbook
- Developer Onboarding
- Incident Management
- Engineering Governance
- GitHub Pull Request Integration
- Knowledge Base

For MVP, fully implement Project Ticketing & Maintenance only.

Future modules should be placeholder pages and placeholder navigation only unless explicitly requested.

Use the name Dev Portal throughout the application.

Do not name the whole product "Ticketing System".

---

# Tech Stack

Backend:

- Go
- Gin framework
- GORM ORM
- MySQL
- REST API
- GitHub OAuth
- Discord Webhook
- JWT or secure HTTP-only cookie authentication
- Clean architecture style

Frontend:

- Next.js App Router
- TypeScript
- Tailwind CSS
- shadcn/ui
- TanStack Query
- React Hook Form
- Zod validation

Database:

- MySQL

Deployment:

- Apache webserver
- No Docker
- No Nginx
- Backend runs as systemd service
- Frontend runs using systemd or PM2
- Apache proxies /api to Go backend
- Apache proxies frontend traffic to Next.js

---

# Product Goal

The Dev Portal should help Lead Developers and Project Managers:

- See projects currently in development
- See projects currently in maintenance
- Track active tickets
- Find unassigned tickets
- Know who is working on each ticket
- Prioritize tickets
- Monitor project progress
- Monitor developer workload
- Review communication history
- Review change history
- Measure developer performance
- Build a foundation for engineering governance

---

# Main MVP Scope

Implement these modules fully:

- GitHub OAuth Login
- User Approval Flow
- Role-Based Access Control
- Project Management
- Project Developers
- Ticket Management
- Multi-Developer Assignment
- Ticket Status Tracking
- Ticket Comments
- Ticket Worklogs / Duration
- Ticket Activity Logs
- Discord Webhook Notification
- Developer Workload
- Basic Performance Reports
- Settings for Users, Roles, GitHub, and Discord

Future modules must only be placeholders:

- Documentation
- Service Catalog
- Deployments
- API Docs
- Playbooks
- Onboarding
- Incidents

---

# Engineering Rules

Write code as if it will be maintained by a serious engineering team.

Rules:

- Follow DRY.
- Follow KISS.
- Avoid spaghetti code.
- Avoid over-engineering.
- Prefer readability over cleverness.
- Keep files small and focused.
- Keep business logic out of handlers/controllers.
- Keep database queries in repositories.
- Keep business rules in services.
- Keep validation centralized.
- Keep constants and enums centralized.
- Keep permission logic centralized.
- Use dependency injection where appropriate.
- Make services testable.
- Avoid duplicated response formatting.
- Avoid deeply nested conditions.
- Use transactions for multi-record operations.
- Add indexes where needed.
- Handle errors properly.
- Do not expose internal errors to the frontend.
- Do not expose raw database models directly to frontend.
- Do not hardcode enum strings everywhere.
- Do not let Discord failures break ticket creation or assignment.
- Do not let GitHub OAuth failures create inconsistent user data.
- Do not use Docker.
- Do not use Nginx.

---

# Repository Structure

Use this structure:

dev-portal/
- backend/
- frontend/
- docs/
- README.md

---

# Backend Structure

backend/
- cmd/
  - api/
    - main.go
- internal/
  - config/
  - database/
  - middleware/
  - modules/
    - auth/
    - users/
    - roles/
    - projects/
    - tickets/
    - comments/
    - worklogs/
    - discord/
    - reports/
    - activity/
    - placeholders/
  - pkg/
    - response/
    - errors/
    - validator/
    - security/
    - logger/
- migrations/
- scripts/
  - seed.go
- tests/
- go.mod
- go.sum
- .env.example

Each backend module must use this structure:

internal/modules/{module}/
- model.go
- dto.go
- repository.go
- service.go
- handler.go
- routes.go
- service_test.go

## Backend Layer Rules

### handler.go

- Handles HTTP request and response only.
- Must not contain business logic.
- Must call service layer.
- Must use consistent response format.

### service.go

- Contains business rules.
- Must be testable.
- Must not depend directly on Gin context.
- Must not format HTTP responses.

### repository.go

- Contains database operations.
- Must not contain business rules.
- Must use GORM cleanly.

### dto.go

- Contains request and response DTOs.
- Do not expose GORM models directly to frontend.

### model.go

- Contains GORM models only.

### routes.go

- Registers module routes.

---

# Frontend Structure

frontend/
- app/
  - login/
  - auth/
    - waiting-approval/
    - rejected/
    - suspended/
  - dashboard/
  - projects/
    - page.tsx
    - create/
    - [slug]/
      - page.tsx
      - tickets/
      - developers/
  - tickets/
    - page.tsx
    - create/
    - [ticketNumber]/
  - my-tickets/
  - developers/
  - reports/
    - performance/
  - docs/
  - service-catalog/
  - deployments/
  - api-docs/
  - playbooks/
  - onboarding/
  - incidents/
  - settings/
    - users/
      - pending/
    - roles/
    - discord/
    - github/
- components/
  - ui/
  - layout/
  - placeholders/
  - projects/
  - tickets/
  - users/
  - reports/
  - shared/
- features/
  - auth/
  - projects/
  - tickets/
  - users/
  - developers/
  - reports/
  - settings/
  - future-modules/
- hooks/
- lib/
  - api.ts
  - auth.ts
  - constants.ts
  - permissions.ts
  - utils.ts
- styles/
  - globals.css
  - design-tokens.css
- types/
- schemas/
- .env.example

---

# Frontend Rules

- Use Tailwind CSS for all styling.
- Use shadcn/ui for base components.
- Use feature-based structure.
- Keep page.tsx files thin.
- Move page sections into components.
- Move API calls into feature services or lib/api.ts.
- Use TanStack Query for server state.
- Use React Hook Form and Zod for forms.
- Create reusable form components.
- Create reusable data table components.
- Create reusable badge components.
- Centralize constants.
- Centralize permissions.
- Avoid business logic directly inside JSX.
- Avoid oversized components.
- Keep components readable and replaceable.

---

# Design Instruction

The final UI design will be provided later in DESIGN.md.

For now:

- Create clean placeholder UI.
- Use dark mode first.
- Use Tailwind CSS.
- Use shadcn/ui.
- Use simple professional developer dashboard style.
- Do not hardcode final visual design deeply.
- Create replaceable layout and UI primitives.
- Use styles/design-tokens.css for future design tokens.
- Use TODO comments where DESIGN.md should be applied.

Example TODO comment:

// TODO: Replace this placeholder style with final design from DESIGN.md.

Create these placeholder components:

- AppShell
- Sidebar
- Topbar
- PageHeader
- StatCard
- DataTableShell
- EmptyState
- StatusBadge
- PriorityBadge
- TimelineItem
- WorkloadCard
- TicketCard
- PlaceholderChart
- ComingSoonPage

---

# Roles

Required roles:

- Super Admin
- Lead Developer
- Project Manager
- Reporter
- Client
- Developer

## Permission Summary

### Super Admin

- Full access.

### Lead Developer

- Manage projects.
- Triage tickets.
- Assign tickets.
- Approve pending users except Super Admin unless explicitly allowed.
- View workload and performance.
- Close tickets.

### Project Manager

- Triage tickets.
- Assign tickets.
- Set priority and due date.
- Monitor progress.
- Close resolved tickets.

### Reporter

- Create tickets on behalf of clients.
- View created tickets.
- Comment and upload attachments.
- Cannot assign developers.

### Client

- Create tickets.
- View own tickets.
- Comment and upload attachments.
- Cannot assign developers.
- Cannot view internal workload.

### Developer

- View assigned tickets.
- Update assigned ticket status.
- Add comments.
- Add worklogs.
- Move ticket to Need Review.

---

# GitHub OAuth Approval Flow

Implement secure GitHub OAuth login with approval flow.

Rules:

- First GitHub login creates user with status pending_approval.
- Pending user must not access dashboard.
- Pending user is redirected to /auth/waiting-approval.
- Super Admin or Lead Developer reviews pending users.
- Approver selects role and approves user.
- After approval:
  - user.status = active
  - role_id is assigned
  - approved_by is set
  - approved_at is set
- Active users can login normally.
- Rejected users go to /auth/rejected.
- Suspended users go to /auth/suspended.
- Pending users can only access waiting approval page.
- Update last_login_at after successful active login.

User statuses:

- pending_approval
- active
- rejected
- suspended

---

# Discord Webhook Scope

Use Discord webhook only.

Do not implement:

- Discord Bot
- Discord DM

Requirements:

- Support global Discord webhook.
- Support optional project-specific Discord webhook.
- If project webhook exists and is active, use it.
- Otherwise fallback to global webhook.
- Each user can optionally have discord_user_id and discord_username.
- Mention assigned developers using <@discord_user_id>.
- If developer has no discord_user_id, show name as plain text.
- Log every Discord notification attempt.
- Discord notification failure must not rollback ticket creation or assignment.

MVP Discord events:

- ticket_created
- ticket_assigned

---

# Enums

Project statuses:

- develop
- maintain
- on_hold
- completed
- archived

Ticket types:

- bug
- error
- feature_request
- maintenance
- improvement
- support
- task
- deployment
- documentation

Ticket statuses:

- new
- assigned
- in_progress
- need_review
- need_feedback
- resolved
- closed
- blocked
- reopened

Ticket priorities:

- low
- medium
- high
- urgent

Comment visibility:

- public
- internal

---

# Ticket Workflow

1. Client or Reporter creates ticket.
2. Ticket status becomes new.
3. Discord notification is sent to channel.
4. Project Manager or Lead Developer triages ticket.
5. Priority and due date are set.
6. Ticket is assigned to one or more developers.
7. Discord notification is sent and assigned developers are mentioned.
8. Ticket status becomes assigned.
9. Developer changes status to in_progress.
10. Developer adds comments and worklogs.
11. Developer moves ticket to need_review.
12. Lead Developer or Project Manager reviews ticket.
13. If approved, ticket becomes resolved.
14. Client or Reporter validates result.
15. Ticket becomes closed.
16. If issue still exists, ticket can be reopened.

---

# Required Database Tables

- users
- roles
- projects
- project_developers
- tickets
- ticket_assignees
- ticket_comments
- ticket_worklogs
- ticket_attachments
- ticket_activities
- discord_webhooks
- discord_notifications
- notifications
- app_settings

Future modules should not get full tables yet unless explicitly requested.

---

# Main API Endpoints

## Auth

- GET /api/auth/github/login
- GET /api/auth/github/callback
- GET /api/auth/me
- POST /api/auth/logout

## Users

- GET /api/users
- GET /api/users/pending
- POST /api/users/:id/approve
- POST /api/users/:id/reject
- POST /api/users/:id/suspend
- POST /api/users/:id/activate
- PUT /api/users/:id/discord

## Projects

- GET /api/projects
- POST /api/projects
- GET /api/projects/:slug
- PUT /api/projects/:id
- DELETE /api/projects/:id
- GET /api/projects/:id/developers
- POST /api/projects/:id/developers
- DELETE /api/projects/:id/developers/:developerId

## Tickets

- GET /api/tickets
- POST /api/tickets
- GET /api/tickets/:ticketNumber
- PUT /api/tickets/:id
- POST /api/tickets/:id/assign
- POST /api/tickets/:id/status
- POST /api/tickets/:id/priority
- POST /api/tickets/:id/close
- POST /api/tickets/:id/reopen

## Comments

- GET /api/tickets/:id/comments
- POST /api/tickets/:id/comments

## Worklogs

- GET /api/tickets/:id/worklogs
- POST /api/tickets/:id/worklogs
- GET /api/users/:id/worklogs

## Reports

- GET /api/reports/dashboard
- GET /api/reports/developer-workload
- GET /api/reports/developer-performance
- GET /api/reports/project-performance

## Discord Settings

- GET /api/settings/discord-webhooks
- POST /api/settings/discord-webhooks
- PUT /api/settings/discord-webhooks/:id
- POST /api/settings/discord-webhooks/:id/test

---

# API Response Format

Success:

{
  "success": true,
  "message": "Success message",
  "data": {}
}

Error:

{
  "success": false,
  "message": "User friendly error message",
  "errors": {}
}

---

# Validation Rules

Validate every request.

Rules:

- Reject invalid enum values.
- Validate project status.
- Validate ticket type.
- Validate ticket status.
- Validate ticket priority.
- Validate due dates.
- Validate assignee list.
- Validate role assignment during approval.
- Prevent client from assigning developer.
- Prevent developer from changing priority.
- Prevent pending users from accessing protected routes.
- Prevent rejected users from accessing protected routes.
- Prevent suspended users from accessing protected routes.
- Only active users can access application APIs.
- Clients can only see their own tickets unless permitted.
- Reporters can only see tickets they created or handle unless permitted.

---

# Activity Logs

Create ticket activity logs when:

- Ticket is created
- Ticket is assigned
- Assignee is added
- Assignee is removed
- Status changes
- Priority changes
- Due date changes
- Comment is added
- Worklog is added
- Attachment is uploaded
- Ticket is resolved
- Ticket is closed
- Ticket is reopened

---

# Dashboard Requirements

## Lead Developer / Project Manager

- Total develop projects
- Total maintain projects
- Total active tickets
- Total new tickets
- Total unassigned tickets
- Total urgent tickets
- Total blocked tickets
- Total overdue tickets
- Tickets by status
- Tickets by priority
- Developer workload summary
- Recent ticket activity
- Recent client/reporter tickets

## Developer

- My assigned tickets
- My in progress tickets
- My blocked tickets
- My tickets needing review
- Due soon tickets
- My worklog summary this week

## Client / Reporter

- My created tickets
- Active tickets
- Tickets needing feedback
- Resolved tickets
- Ticket history

---

# Performance Reports

## Developer Performance

- Total assigned tickets
- Total completed tickets
- Total active tickets
- Total blocked tickets
- Total overdue tickets
- Average resolution time
- Total work duration
- Reopened ticket count
- On-time completion rate

## Project Performance

- Total tickets
- Open tickets
- Closed tickets
- Urgent tickets
- Bug count
- Feature request count
- Average resolution time
- Ticket trend per week/month

## Team Workload

- Tickets per developer
- In progress tickets per developer
- Blocked tickets per developer
- Overdue tickets per developer
- Completed tickets this week

---

# Apache Deployment

Use Apache only.

Do not use Nginx.

Apache behavior:

- https://your-domain.com/ proxies to Next.js frontend on 127.0.0.1:3000
- https://your-domain.com/api/* proxies to Go backend on 127.0.0.1:8080

Required Apache modules:

- proxy
- proxy_http
- headers
- rewrite
- ssl

Generate deployment docs:

- docs/deployment/backend-systemd.service
- docs/deployment/frontend-systemd.service
- docs/deployment/apache-vhost.conf

README must include:

- Local setup without Docker
- MySQL setup
- Backend setup
- Frontend setup
- GitHub OAuth setup
- Discord webhook setup
- Build Go binary
- Run backend with systemd
- Build frontend
- Run frontend with systemd or PM2
- Apache reverse proxy setup
- Required Apache modules
- HTTPS setup with Certbot
- Example Apache VirtualHost

---

# Environment Examples

Backend .env.example:

APP_ENV=development
APP_PORT=8080
APP_URL=http://localhost:8080
FRONTEND_URL=http://localhost:3000

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password
DB_NAME=dev_portal

JWT_SECRET=change-me
COOKIE_DOMAIN=localhost

GITHUB_CLIENT_ID=
GITHUB_CLIENT_SECRET=
GITHUB_CALLBACK_URL=http://localhost:8080/api/auth/github/callback

DISCORD_GLOBAL_WEBHOOK_URL=

Frontend .env.example:

NEXT_PUBLIC_API_URL=http://localhost:8080/api
NEXT_PUBLIC_APP_URL=http://localhost:3000

Production frontend API:

NEXT_PUBLIC_API_URL=https://your-domain.com/api

---

# Testing Requirements

Backend service tests must cover at least:

- GitHub first login creates pending user
- Pending user cannot access dashboard
- Approving user activates account
- Client/reporter can create ticket
- Ticket creation triggers Discord notification log
- Ticket assignment supports multiple developers
- Assignment triggers Discord notification log
- Discord failure does not rollback ticket assignment
- Developer can add worklog
- Role permission checks work correctly

Frontend:

- Keep components testable.
- Keep business logic out of components.
- Use reusable hooks.
- Keep placeholder UI replaceable with DESIGN.md.

---

# Seed Data

Create seed data for:

Roles:

- Super Admin
- Lead Developer
- Project Manager
- Reporter
- Client
- Developer

Initial users:

- Super Admin
- Lead Developer
- Project Manager
- Reporter
- Client
- Developer

Projects:

- Belanja Smart with status maintain
- Qaraa Pages with status develop
- Alquran.ai Console with status maintain
- Sadana Gadai Syariah with status maintain

Tickets:

- Sample bug ticket
- Sample error ticket
- Sample feature request
- Sample maintenance ticket
- Sample blocked ticket
- Sample urgent ticket

Also create:

- Sample comments
- Sample worklogs
- Sample activity logs
- Sample ticket assignees

---

# Development Order

Implement in this order:

## Phase 1

- Backend project setup
- Database connection
- Migration structure
- Role and user models
- GitHub OAuth login
- User approval flow
- RBAC middleware

## Phase 2

- Project CRUD
- Project developer management
- Ticket CRUD
- Ticket number generation
- Ticket detail API

## Phase 3

- Multi-assignee ticket assignment
- Ticket status update
- Ticket priority update
- Ticket comments
- Ticket worklogs
- Ticket activity logs

## Phase 4

- Discord webhook configuration
- Ticket created notification
- Ticket assigned notification with developer mentions
- Discord notification logs

## Phase 5

- Dashboard API
- Developer workload API
- Performance report API

## Phase 6

- Frontend placeholder layout
- Tailwind CSS setup
- shadcn/ui setup
- Design token placeholder setup
- Login pages
- Dashboard page
- Project pages
- Ticket pages
- Ticket detail page
- User approval page
- Discord settings page
- Reports page
- Future module placeholder pages

## Phase 7

- Tests
- README
- Deployment docs
- Systemd examples
- Apache VirtualHost example

---

# Final Instruction

Before writing code:

1. Analyze requirements.
2. Propose final folder structure.
3. Define database models and relationships.
4. Define API contracts.
5. Define permission matrix.
6. Define placeholder UI component architecture.
7. Then implement module by module.

When implementing:

- Do not create messy code.
- Do not put everything in one file.
- Do not skip error handling.
- Do not skip validation.
- Do not hardcode enum strings everywhere.
- Do not duplicate business logic.
- Do not expose raw database models directly to frontend.
- Do not make frontend page files too large.
- Do not hardcode final visual design.
- Do not use Docker.
- Do not use Nginx.
- Use Apache deployment examples only.
- Do not implement full future modules outside the requested MVP.
- Future modules must be placeholders only unless explicitly requested.

The final result must look like it was built by a senior developer who cares about maintainability, readability, testability, clean architecture, long-term team development, and frontend design replaceability through DESIGN.md.

