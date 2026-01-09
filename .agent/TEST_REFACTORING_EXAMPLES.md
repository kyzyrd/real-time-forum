# Test Refactoring Examples

This document shows before/after examples of refactoring tests using the new utilities.

## Example 1: Fixing Flaky Websocket Test

### Before (Flaky)
```go
func TestHub_Run(t *testing.T) {
    hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, nil)
    go hub.Run(context.Background())

    t.Run("Register", func(t *testing.T) {
        client := &Client{UserID: 1, send: make(chan []byte, 1)}
        hub.register <- client

        // ❌ FLAKY: Assumes 50ms is enough
        time.Sleep(50 * time.Millisecond)

        online := hub.GetOnlineUsers()
        if len(online) != 1 || online[0] != 1 {
            t.Errorf("Expected user 1 to be online, got %v", online)
        }
    })
}
```

### After (Reliable)
```go
func TestHub_Run(t *testing.T) {
    hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, nil)
    go hub.Run(context.Background())

    t.Run("Register", func(t *testing.T) {
        client := &Client{UserID: 1, send: make(chan []byte, 1)}
        hub.register <- client

        // ✅ RELIABLE: Waits for actual condition
        testutil.WaitForCondition(t, testutil.DefaultTestTimeout, func() bool {
            online := hub.GetOnlineUsers()
            return len(online) == 1 && online[0] == 1
        })

        online := hub.GetOnlineUsers()
        if len(online) != 1 || online[0] != 1 {
            t.Errorf("Expected user 1 to be online, got %v", online)
        }
    })
}
```

---

## Example 2: Using Channel Helpers

### Before
```go
t.Run("Private Message", func(t *testing.T) {
    sender := &Client{UserID: 1, send: make(chan []byte, 10)}
    receiver := &Client{UserID: 2, send: make(chan []byte, 10)}

    hub.register <- sender
    hub.register <- receiver

    // Drain status updates
    time.Sleep(100 * time.Millisecond)
    for len(sender.send) > 0 {
        <-sender.send
    }
    for len(receiver.send) > 0 {
        <-receiver.send
    }

    // Send message
    hub.broadcast <- wsRaw

    // Wait for message
    select {
    case msg := <-receiver.send:
        // Process message
    case <-time.After(1 * time.Second):
        t.Fatal("Timeout waiting for private message")
    }
})
```

### After
```go
t.Run("Private Message", func(t *testing.T) {
    sender := &Client{UserID: 1, send: make(chan []byte, 10)}
    receiver := &Client{UserID: 2, send: make(chan []byte, 10)}

    hub.register <- sender
    hub.register <- receiver

    // Wait for registration and drain status updates
    testutil.WaitForCondition(t, testutil.DefaultTestTimeout, func() bool {
        return len(hub.GetOnlineUsers()) == 2
    })
    testutil.DrainChannel(sender.send)
    testutil.DrainChannel(receiver.send)

    // Send message
    hub.broadcast <- wsRaw

    // Wait for message with timeout
    msg := testutil.WaitForChannel(t, receiver.send, testutil.DefaultTestTimeout)
    
    // Process message
    var wrap struct {
        Type string         `json:"type"`
        Data models.Message `json:"data"`
    }
    if err := json.Unmarshal(msg, &wrap); err != nil {
        t.Fatalf("Failed to unmarshal: %v", err)
    }
    if wrap.Type != "private_message" || wrap.Data.Body != "hello" {
        t.Errorf("Incorrect message: %+v", wrap)
    }
})
```

---

## Example 3: Using Test Constants

### Before
```go
func TestHandler_Login(t *testing.T) {
    mockRepo := &testutil.MockAuthRepo{
        LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
            if email == "test@example.com" && password == "Password123!" {
                return &models.User{ID: 1, Role: models.RoleUser}, nil
            }
            return nil, validator.ErrInvalidCredentials
        },
    }

    payload := map[string]string{
        "email":    "test@example.com",
        "password": "Password123!",
    }
    // ...
}
```

### After
```go
func TestHandler_Login(t *testing.T) {
    mockRepo := &testutil.MockAuthRepo{
        LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
            if email == testutil.ValidTestEmail && password == testutil.ValidTestPassword {
                return &models.User{
                    ID:   testutil.TestUserID,
                    Role: testutil.TestRoleUser,
                }, nil
            }
            return nil, validator.ErrInvalidCredentials
        },
    }

    payload := testutil.ValidLoginRequest
    // ...
}
```

---

## Example 4: Using Shared Database Setup

### Before
```go
func TestRepository_CreatePost(t *testing.T) {
    db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
    if err != nil {
        t.Fatalf("Failed to open db: %v", err)
    }
    defer db.Close()

    // Create schema
    _, err = db.Exec(`CREATE TABLE users (...)`)
    if err != nil {
        t.Fatalf("Failed to create users table: %v", err)
    }
    _, err = db.Exec(`CREATE TABLE posts (...)`)
    if err != nil {
        t.Fatalf("Failed to create posts table: %v", err)
    }
    _, err = db.Exec(`CREATE TABLE categories (...)`)
    if err != nil {
        t.Fatalf("Failed to create categories table: %v", err)
    }

    // Insert test data
    _, err = db.Exec(`INSERT INTO users (id, email, username) VALUES (1, 'test@example.com', 'testuser')`)
    if err != nil {
        t.Fatalf("Failed to insert test user: %v", err)
    }

    // Now run actual test
    repo := NewRepository(db)
    // ...
}
```

### After
```go
func TestRepository_CreatePost(t *testing.T) {
    db, cleanup := testutil.SetupTestDBWithData(t)
    defer cleanup()

    // Test data already inserted, ready to test
    repo := NewRepository(db)
    // ...
}
```

---

## Example 5: Proper Subtest Cleanup

### Before (Cleanup doesn't run for subtests)
```go
func TestHandler_CRUD(t *testing.T) {
    db, cleanup := setupDB(t)
    defer cleanup()  // ❌ Won't run if subtest fails

    t.Run("Create", func(t *testing.T) {
        // Test create
    })

    t.Run("Read", func(t *testing.T) {
        // Test read
    })
}
```

### After (Proper cleanup)
```go
func TestHandler_CRUD(t *testing.T) {
    t.Run("Create", func(t *testing.T) {
        db, cleanup := testutil.SetupTestDBWithData(t)
        t.Cleanup(cleanup)  // ✅ Runs even if test fails

        // Test create
    })

    t.Run("Read", func(t *testing.T) {
        db, cleanup := testutil.SetupTestDBWithData(t)
        t.Cleanup(cleanup)  // ✅ Runs even if test fails

        // Test read
    })
}
```

---

## Example 6: Consistent Error Handling

### Before (Inconsistent)
```go
func TestValidation(t *testing.T) {
    // Setup failure - should use Fatal
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Error("Failed to open db")  // ❌ WRONG - should be Fatal
        return
    }

    // Assertion - should use Error
    result, err := DoSomething()
    if err != nil {
        t.Fatal("Expected no error")  // ❌ WRONG - should be Error
    }

    // Another assertion
    if result != expected {
        t.Fatalf("Got %v, want %v", result, expected)  // ❌ WRONG - should be Errorf
    }
}
```

### After (Consistent)
```go
func TestValidation(t *testing.T) {
    // Setup failure - use Fatal (can't continue)
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("Failed to open db: %v", err)  // ✅ CORRECT
    }

    // Assertion - use Error (want to see all failures)
    result, err := DoSomething()
    if err != nil {
        t.Errorf("Expected no error, got: %v", err)  // ✅ CORRECT
    }

    // Another assertion
    if result != expected {
        t.Errorf("Got %v, want %v", result, expected)  // ✅ CORRECT
    }
}
```

---

## Example 7: Test Documentation

### Before (Unclear purpose)
```go
func TestHub_BroadcastStatusUpdate_WithUsername(t *testing.T) {
    mockUserRepo := &testutil.MockUserRepo{
        GetByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
            return &models.User{ID: id, Username: "testuser123"}, nil
        },
    }
    hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, mockUserRepo)
    // ... complex test logic
}
```

### After (Clear purpose)
```go
// TestHub_BroadcastStatusUpdate_WithUsername verifies that when a user comes online,
// all other connected users receive a status update message that includes:
// - The user's ID
// - The user's username (fetched from the user repository)
// - The online status (true)
//
// This is important because the frontend displays "User X is now online" messages.
func TestHub_BroadcastStatusUpdate_WithUsername(t *testing.T) {
    mockUserRepo := &testutil.MockUserRepo{
        GetByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
            return &models.User{ID: id, Username: "testuser123"}, nil
        },
    }
    hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, mockUserRepo)
    // ... complex test logic
}
```

---

## Migration Checklist

When refactoring a test file:

- [ ] Replace `time.Sleep()` with `WaitForCondition()` or `WaitForChannel()`
- [ ] Replace hardcoded values with constants from `testutil.constants.go`
- [ ] Use `SetupTestDB()` or `SetupTestDBWithData()` instead of manual setup
- [ ] Use `t.Cleanup()` for proper cleanup in subtests
- [ ] Use `t.Fatal*()` only for setup failures
- [ ] Use `t.Error*()` for assertions
- [ ] Add documentation comments for complex tests
- [ ] Use `DrainChannel()` to clean up pending messages
- [ ] Run tests multiple times to verify stability: `go test -count=10 ./...`

---

## Testing the Refactored Tests

After refactoring, verify stability:

```bash
# Run tests 10 times to check for flakiness
go test -count=10 ./internal/websocket/...

# Run with race detector
go test -race ./internal/websocket/...

# Run with verbose output
go test -v ./internal/websocket/...

# Check coverage
go test -cover ./internal/websocket/...
```

Expected results:
- ✅ All runs pass consistently
- ✅ No race conditions detected
- ✅ Tests complete faster (no unnecessary sleeps)
- ✅ Clearer error messages when tests fail
