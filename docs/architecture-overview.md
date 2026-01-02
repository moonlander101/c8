# Project Structure Overview

This is a **modular monolith** written in Go that implements **hexagonal architecture** (also known as ports and adapters architecture). Here's a detailed breakdown:

---

## **Project Layout**

```
c8/
├── cmd/api/                    # Application entry point
├── modules/                    # Business modules (bounded contexts)
│   ├── chat/                   # Chat module
│   └── auth/                   # Auth module (empty/planned)
└── go.mod                      # Go module definition
```

---

## **Architecture Overview**

### **Modular Monolith Characteristics:**
- Multiple independent modules (`chat`, `auth`) organized as bounded contexts
- Each module is self-contained with its own internal structure
- Single deployment unit (monolith) but logically separated modules
- Modules communicate through well-defined interfaces

### **Hexagonal Architecture Layers:**

```
┌─────────────────────────────────────────────┐
│         cmd/api/main.go                     │
│         (Application Bootstrap)             │
└─────────────────┬───────────────────────────┘
                  │
┌─────────────────▼───────────────────────────┐
│    modules/chat/app/api.go                  │
│    (Module Composition Layer)               │
│    - Wires dependencies                     │
│    - Builds handler                         │
└─────────────────┬───────────────────────────┘
                  │
        ┌─────────┴─────────┐
        │                   │
┌───────▼────────┐  ┌──────▼──────────┐
│   ADAPTERS     │  │   DOMAIN CORE   │
│   (External)   │  │   (Hexagon)     │
└────────────────┘  └─────────────────┘
```

---

## **Chat Module Structure**

### **1. Application Layer** (`modules/chat/app/`)
- **api.go**: Module entry point and dependency injection
  - `BuildHandler()`: Wires together all components
  - Creates adapters, services, and routes
  - Returns HTTP handler for integration

### **2. Domain Layer** (`modules/chat/internal/domain/`)
The **core business logic** - framework-agnostic and isolated:
- **chat_channel.go**: 
  - `ChatChannel`: Full entity with metadata
  - `ChatChannelSummary`: Lightweight DTO for listings
- **chat_group.go**: Aggregates chat channels
- **server.go**: Top-level aggregate containing chat groups

**Characteristics:**
- No external dependencies
- Pure business entities
- Rich domain models

### **3. Ports Layer** (`modules/chat/internal/ports/`)
Defines **interfaces** (contracts) for the hexagon:

**Inbound Ports (Driving):**
- **chat_service.go**: 
  - `ChatService` interface
  - Defines business operations (e.g., `ListChats`)
  - Called by adapters

**Outbound Ports (Driven):**
- **chat_repository.go**:
  - `ChatRepository` interface
  - Defines data persistence contract
  - Implemented by infrastructure adapters

### **4. Services Layer** (`modules/chat/internal/services/`)
Implements **business logic** (orchestration):
- **chat.go**:
  - `chatService`: Implements `ports.ChatService`
  - Orchestrates domain logic and repository calls
  - Transforms domain entities to DTOs
  - Example: `ListChats()` fetches from repo and maps to summaries

### **5. Adapters Layer** (`modules/chat/internal/adapters/`)
External-facing implementations:

**Infrastructure Adapters (Outbound):**
- **`memory/`**: In-memory data persistence
  - **db.go**: Implements `ports.ChatRepository`
  - Contains dummy data for development
  - **dto.go**: Currently empty
- **`mongo/`**: MongoDB adapter (planned/empty)

**Web Adapters (Inbound):**
- **`web_server/`**: HTTP/REST adapter
  - **router.go**:
    - `ChatRouteBuilder`: Builds HTTP routes
    - Depends on `ports.ChatService`
    - Handles HTTP concerns (JSON marshaling, status codes)
    - Maps HTTP requests to service calls

---

## **Request Flow Example**

```
HTTP Request
     ↓
[main.go] → Bootstraps application
     ↓
[app/api.go] → Wires dependencies
     ↓
[web_server/router.go] → Handles HTTP (ListChats endpoint)
     ↓
[services/chat.go] → Business logic (ChatService.ListChats)
     ↓
[memory/db.go] → Data access (ChatRepository.ListChats)
     ↓
[domain] → Returns ChatChannel entities
     ↓
[services] → Transforms to ChatChannelSummary
     ↓
[web_server] → Serializes to JSON
     ↓
HTTP Response
```

---

## **Hexagonal Architecture Benefits in This Project**

1. **Dependency Inversion**: Core domain doesn't depend on infrastructure
2. **Testability**: Can swap `memory.InMemoryDB` with `mongo.MongoDB` without changing business logic
3. **Framework Independence**: Domain entities have no HTTP/DB framework knowledge
4. **Multiple Adapters**: Can add GraphQL adapter alongside REST without touching core
5. **Clear Boundaries**: `internal/` package enforces encapsulation

---

## **Key Design Patterns**

- **Dependency Injection**: Manual wiring in api.go
- **Repository Pattern**: `ChatRepository` abstraction
- **Service Layer**: Orchestrates domain logic
- **DTO Pattern**: `ChatChannelSummary` vs `ChatChannel`
- **Port/Adapter Pattern**: Clear separation between ports and their implementations

---

## **Current Implementation Status**

✅ **Implemented:**
- Chat module with hexagonal architecture
- In-memory repository adapter
- REST API adapter
- Basic chat channel listing functionality

🔄 **Planned/Incomplete:**
- `auth/` module (empty)
- `mongo/` adapter (directory exists but empty)
- Additional chat features

---

## **Future Considerations**

This architecture provides excellent scalability:
- New modules can be added following the same pattern
- The modular monolith can eventually be split into microservices if needed
- Each module is already well-bounded with clear interfaces
- Adapters can be swapped without affecting business logic

---

## **Cross-Module Communication**

### **Anti-Corruption Layer Pattern**

When modules need to communicate, we use **adapters** to prevent tight coupling:

**Example: Auth module providing authentication to Chat module**

1. **Chat module defines its own interface** ([modules/chat/api/auth_provider.go](modules/chat/api/auth_provider.go)):
   ```go
   type AuthProvider interface {
       Verify(ctx context.Context, token string) (TokenValue, error)
   }
   ```

2. **Auth module owns its domain types** ([modules/auth/internal/domain/token.go](modules/auth/internal/domain/token.go)):
   ```go
   type Token struct {
       UserID string
   }
   ```

3. **Auth module exposes public API** ([modules/auth/api/auth_service.go](modules/auth/api/auth_service.go)):
   ```go
   type AuthService interface {
       Verify(ctx context.Context, token string) (TokenValue, error)
   }
   ```

4. **Adapter translates between modules** ([modules/auth/internal/adapters/chat_provider_adapter.go](modules/auth/internal/adapters/chat_provider_adapter.go)):
   ```go
   // ChatAuthProviderAdapter implements chat.AuthProvider using auth.AuthService
   type ChatAuthProviderAdapter struct {
       authService api.AuthService
   }
   
   func (a *ChatAuthProviderAdapter) Verify(ctx context.Context, token string) (chatapi.TokenValue, error) {
       authToken, err := a.authService.Verify(ctx, token)
       // Translate auth types → chat types
       return chatapi.TokenValue{ID: authToken.UserID}, err
   }
   ```

**Benefits:**
- ✅ No direct dependencies between module internals
- ✅ Each module owns its own types
- ✅ Changes in one module don't break others
- ✅ Modules can be extracted to separate services easily

**Integration Example:**
```go
// In main.go or module composition layer
authService, chatAuthProvider := auth.BuildModule(authRepo)
chatService := chat.BuildModule(chatRepo, chatAuthProvider)
```
