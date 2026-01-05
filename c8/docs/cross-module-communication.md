# Cross-Module Communication Pattern

## Problem
The auth module was directly returning types from the chat module's API (`chat/api.TokenValue`), creating circular dependencies and tight coupling.

## Solution: Anti-Corruption Layer

Each module defines its own types and uses **adapters** to translate when crossing module boundaries.

## Architecture Flow

```
┌─────────────────────────────────────────────────────────────┐
│                      CHAT MODULE                            │
├─────────────────────────────────────────────────────────────┤
│  chat/api/                                                  │
│    └── auth_provider.go                                     │
│        • AuthProvider interface (defines contract)          │
│        • TokenValue { ID string }                           │
│                                                              │
│  chat/internal/services/                                    │
│    └── chat.go                                              │
│        • Uses AuthProvider interface                        │
│        • No knowledge of auth module internals              │
└─────────────────────────────────────────────────────────────┘
                            ▲
                            │ implements AuthProvider
                            │
┌───────────────────────────┴─────────────────────────────────┐
│                   AUTH MODULE                               │
├─────────────────────────────────────────────────────────────┤
│  auth/internal/adapters/                                    │
│    └── chat_provider_adapter.go                             │
│        • ChatAuthProviderAdapter                            │
│        • Implements chat.AuthProvider                       │
│        • Translates auth types → chat types                 │
│                                                              │
│                            ▲                                 │
│                            │ uses                            │
│                            │                                 │
│  auth/api/                                                  │
│    └── auth_service.go                                      │
│        • AuthService interface (public contract)            │
│        • TokenValue { UserID string }                       │
│                                                              │
│                            ▲                                 │
│                            │ implements                      │
│                            │                                 │
│  auth/internal/adapters/                                    │
│    └── public_api.go                                        │
│        • PublicAuthService                                  │
│        • Implements auth.AuthService                        │
│        • Translates domain → public API                     │
│                                                              │
│                            ▲                                 │
│                            │ uses                            │
│                            │                                 │
│  auth/internal/ports/                                       │
│    └── service.go                                           │
│        • AuthService interface (internal)                   │
│        • Returns domain.Token                               │
│                                                              │
│                            ▲                                 │
│                            │ implements                      │
│                            │                                 │
│  auth/internal/services/                                    │
│    └── auth.go                                              │
│        • authService (implementation)                       │
│        • Business logic                                     │
│                                                              │
│  auth/internal/domain/                                      │
│    └── token.go                                             │
│        • Token { UserID string }                            │
│        • Core domain type                                   │
└─────────────────────────────────────────────────────────────┘
```

## Type Translation Flow

```
1. Internal Domain (auth module)
   domain.Token { UserID: "user123" }
                    ↓
2. Public API (auth module)
   api.TokenValue { UserID: "user123" }
                    ↓
3. Chat API (chat module)
   chatapi.TokenValue { ID: "user123" }
```

## Key Components

### 1. Chat Module Requirements
- **Interface**: `chat/api.AuthProvider`
- **Return Type**: `chat/api.TokenValue`
- **Responsibility**: Defines what it needs, doesn't care about implementation

### 2. Auth Module Internal
- **Domain**: `domain.Token` (internal business entity)
- **Port**: `ports.AuthService` (internal interface)
- **Service**: `services.authService` (business logic)

### 3. Auth Module Adapters

#### a) Public API Adapter
```go
// Translates: domain.Token → api.TokenValue
type PublicAuthService struct {
    internal ports.AuthService
}
```

#### b) Chat Provider Adapter
```go
// Translates: api.TokenValue → chatapi.TokenValue
type ChatAuthProviderAdapter struct {
    authService api.AuthService
}
```

## Benefits

| Aspect | Before | After |
|--------|--------|-------|
| **Coupling** | Auth depends on Chat | Modules are independent |
| **Type Ownership** | Chat owns TokenValue | Each module owns its types |
| **Testing** | Hard to test in isolation | Easy to mock interfaces |
| **Evolution** | Changes break other modules | Adapters isolate changes |
| **Deployment** | Must deploy together | Can separate later |

## Usage Example

```go
// In factory.go or main.go
package auth

func BuildModule(repo ports.AuthRepository) (api.AuthService, chatapi.AuthProvider) {
    // 1. Build core service
    internalService := services.NewAuthService(repo)
    
    // 2. Wrap in public API adapter
    publicService := adapters.NewPublicAuthService(internalService)
    
    // 3. Create chat-compatible adapter
    chatProvider := adapters.NewChatAuthProviderAdapter(publicService)
    
    return publicService, chatProvider
}

// In chat module composition
chatService := services.NewChatService(repo, chatAuthProvider)
```

## Design Principles Applied

1. **Dependency Inversion**: Modules depend on abstractions (interfaces), not concretions
2. **Single Responsibility**: Each adapter has one translation job
3. **Open/Closed**: Can add new adapters without modifying existing code
4. **Interface Segregation**: Each module defines only what it needs
5. **Don't Repeat Yourself**: Type translation logic centralized in adapters

## When to Use This Pattern

✅ **Use when:**
- Modules need to communicate across boundaries
- You want to prevent tight coupling
- Different modules have different representations of similar concepts
- You plan to potentially extract modules later

❌ **Don't use when:**
- Within the same module (use direct types)
- Performance is absolutely critical and translation overhead matters
- The types are identical and unlikely to diverge
