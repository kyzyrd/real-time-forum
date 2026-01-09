# Test Suite Quick Wins - Action Plan

## 🎯 Top 3 Critical Issues to Fix Now

### 1. ⚠️ CRITICAL: Flaky Websocket Tests (4 hours)

**Problem:** Tests use `time.Sleep()` for synchronization, causing random failures.

**Files:**
- `internal/websocket/hub_test.go` (11 occurrences)
- `internal/websocket/client_test.go` (1 occurrence)

**Solution:**
```go
// Add to internal/testutil/sync.go
func WaitForCondition(t *testing.T, timeout time.Duration, condition func() bool) {
    t.Helper()
    deadline := time.Now().Add(timeout)
    ticker := time.NewTicker(10 * time.Millisecond)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            if condition() {
                return
            }
            if time.Now().After(deadline) {
                t.Fatal("timeout waiting for condition")
            }
        }
    }
}

// Usage in tests
WaitForCondition(t, 1*time.Second, func() bool {
    return len(hub.GetOnlineUsers()) == expectedCount
})
```

---

### 2. 🔧 HIGH: Standardize Test Error Handling (2 hours)

**Problem:** Inconsistent use of `t.Fatal()` vs `t.Error()`.

**Rule to Apply:**
- ✅ Use `t.Fatal*()` for **setup failures** (can't continue test)
- ✅ Use `t.Error*()` for **assertion failures** (want to see all failures)

**Examples to Fix:**
```go
// ❌ WRONG - assertion should use t.Error
if err == nil {
    t.Fatal("Expected error for empty body")
}

// ✅ CORRECT
if err == nil {
    t.Error("Expected error for empty body")
}

// ✅ CORRECT - setup failure
db, err := sql.Open("sqlite3", ":memory:")
if err != nil {
    t.Fatalf("Failed to open db: %v", err)
}
```

**Action:** Search and replace pattern across all `*_test.go` files.

---

### 3. 📝 HIGH: Extract Magic Numbers (3 hours)

**Problem:** Hardcoded values make tests hard to understand and maintain.

**Solution:**
```go
// Create internal/testutil/constants.go
package testutil

import "time"

const (
    // Test data constants
    ValidTestEmail    = "test@example.com"
    ValidTestPassword = "Password123!"
    ValidTestUsername = "testuser"
    
    // Size limits
    MaxCommentBodyLength = 5000
    MaxPostTitleLength   = 200
    
    // Timeouts
    DefaultTestTimeout = 1 * time.Second
    QuickTestTimeout   = 100 * time.Millisecond
    
    // Test IDs
    TestUserID     = 1
    TestPostID     = 1
    TestCommentID  = 1
)
```

**Files to Update:** All `*_test.go` files with hardcoded values.

---

## 🚀 Medium Priority Improvements (8 hours total)

### 4. Create Shared Test Database Setup (2 hours)

```go
// internal/testutil/database.go
func SetupTestDB(t *testing.T) (*sql.DB, func()) {
    t.Helper()
    db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
    if err != nil {
        t.Fatalf("Failed to open test db: %v", err)
    }
    
    // Load schema
    schema, _ := os.ReadFile("../../schema.sql")
    if _, err := db.Exec(string(schema)); err != nil {
        t.Fatalf("Failed to create schema: %v", err)
    }
    
    cleanup := func() {
        db.Close()
    }
    
    return db, cleanup
}
```

**Benefit:** Eliminates ~200 lines of duplicate setup code.

---

### 5. Fix Subtest Cleanup (2 hours)

**Pattern to Apply:**
```go
// ❌ WRONG - cleanup doesn't run for subtests
func TestHandler(t *testing.T) {
    db, cleanup := setup()
    defer cleanup()
    
    t.Run("subtest", func(t *testing.T) {
        // cleanup won't run if this fails
    })
}

// ✅ CORRECT - cleanup runs per subtest
func TestHandler(t *testing.T) {
    t.Run("subtest", func(t *testing.T) {
        db, cleanup := setup()
        t.Cleanup(cleanup)  // or defer cleanup()
        // ...
    })
}
```

**Files:** ~8 handler test files with subtests.

---

### 6. Add Test Documentation (2 hours)

**Pattern:**
```go
// TestHub_Run verifies the hub's main event loop correctly handles:
// - Client registration and unregistration
// - Private message routing between users
// - Status update broadcasts
// - Graceful shutdown on context cancellation
//
// This is an integration test that exercises the full hub lifecycle.
func TestHub_Run(t *testing.T) {
```

**Files:** All complex test files (websocket, auth, posts).

---

### 7. Create Test Data Factories (2 hours)

```go
// internal/testutil/factories.go
type UserBuilder struct {
    user *models.User
}

func NewUserBuilder() *UserBuilder {
    return &UserBuilder{
        user: &models.User{
            ID:       1,
            Email:    ValidTestEmail,
            Username: ValidTestUsername,
            Role:     models.RoleUser,
        },
    }
}

func (b *UserBuilder) WithRole(role string) *UserBuilder {
    b.user.Role = role
    return b
}

func (b *UserBuilder) Build() *models.User {
    return b.user
}

// Usage
admin := NewUserBuilder().WithRole(models.RoleAdmin).Build()
```

**Benefit:** Cleaner, more readable test setup.

---

## 📊 Impact Summary

| Priority | Issue | Effort | Impact | ROI |
|----------|-------|--------|--------|-----|
| Critical | Flaky tests | 4h | High | ⭐⭐⭐⭐⭐ |
| High | Error handling | 2h | Medium | ⭐⭐⭐⭐ |
| High | Magic numbers | 3h | Medium | ⭐⭐⭐⭐ |
| Medium | Shared setup | 2h | Medium | ⭐⭐⭐ |
| Medium | Cleanup | 2h | Low | ⭐⭐⭐ |
| Medium | Documentation | 2h | Medium | ⭐⭐⭐ |
| Medium | Factories | 2h | Low | ⭐⭐ |

**Total Effort:** 17 hours (~2 days)  
**Expected Outcome:** Test suite reliability ↑ 40%, maintainability ↑ 50%

---

## 🎬 Getting Started

### Step 1: Fix Flaky Tests (Today)
1. Create `internal/testutil/sync.go` with helper functions
2. Update `internal/websocket/hub_test.go`
3. Update `internal/websocket/client_test.go`
4. Run tests 10 times to verify stability: `go test -count=10 ./internal/websocket/...`

### Step 2: Standardize Patterns (This Week)
1. Create `internal/testutil/constants.go`
2. Update error handling across all tests
3. Extract magic numbers to constants

### Step 3: Reduce Duplication (Next Week)
1. Create shared database setup
2. Fix subtest cleanup
3. Add documentation

---

## ✅ Definition of Done

- [ ] All websocket tests pass 100 consecutive runs
- [ ] No `time.Sleep()` in non-integration tests
- [ ] All magic numbers extracted to constants
- [ ] Consistent `t.Fatal` vs `t.Error` usage
- [ ] Shared test utilities in place
- [ ] Test documentation added for complex tests
- [ ] CI/CD pipeline shows 0% flakiness

---

**Created:** 2026-01-09  
**Owner:** Development Team  
**Review Date:** After completing Priority 1-2 items
