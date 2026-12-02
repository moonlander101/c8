<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/collabor8-dark.png">
    <img src="docs/assets/collabor8-light.png" width="246" height="64" alt="Collabor8">
  </picture>
</h1>

Collabor8 is a workspace for software teams to talk through changes, write up decisions, and read pull requests together. I'm building it to learn how the collaboration tools I use work under the hood.

## What works today

Chat is the first app. Each workspace has channels where teammates can send messages in real time, share images, and react to each other's posts.

With one account, you can create a workspace for your team and join others as a member. Owners choose whether their workspace is public or private. Anyone with an account can find and join a public workspace.

## What's planned

- **Documents** for editing a shared document and seeing teammates' changes as they type.
- **Git** for browsing repository files and reading pull requests inside the workspace.
- **Custom roles** within each app, so a member can moderate Chat conversations without needing to own the workspace.

## Architecture

The Go backend uses hexagonal architecture, also called ports and adapters. Auth, Workspace, and Chat each keep their domain types in `internal/domain` and their use cases in `internal/service`. The interfaces in `internal/ports` describe what callers can do and what the service needs from outside. Each service's `cmd/main.go` connects the service to its adapters.

For example, Chat's HTTP handler calls the service to create a message. The service saves it through a repository port and publishes an event through an event port. MongoDB and Redis adapters handle those operations at runtime, and service tests can supply stubs for both.
