## Step-by-Step Setup & Execution

### Step 1: Create Project Structure
```bash
mkdir long-polling-demo
cd long-polling-demo
```

### Step 2: Initialize Go Module
```bash
go mod init long-polling-demo
```

### Step 3: Create Directories
```bash
mkdir models queue handlers client server
```

### Step 4: Create All Files
Copy each file content from above into respective locations:
- `models/message.go`
- `queue/message_queue.go`
- `handlers/handlers.go`
- `client/client.go`
- `server/main.go`

### Step 5: Run the Application
```bash
go run server/main.go
```

### Step 6: (Optional) Test with curl
In another terminal:

**Poll for messages:**
```bash
curl "http://localhost:8080/poll?lastId=0"
```

**Send a message:**
```bash
curl -X POST http://localhost:8080/send \
  -H "Content-Type: application/json" \
  -d '{"content":"Hello from curl!"}'
```

---

## Expected Output

```
🚀 Server starting on http://localhost:8080

📡 Endpoints:
  GET  /poll?lastId=X  - Long poll for new messages
  POST /send          - Send a new message

👥 Starting clients...
[Client 1] Starting long polling...
[Client 1] Polling (lastID=0)...
[Client 2] Starting long polling...
[Client 2] Polling (lastID=0)...

📨 Sending messages from server...
✅ Sent message 1
[Client 1] Received 1 message(s):
  - [ID:1] Hello from server! This is message 1 (at 14:23:45)
[Client 2] Received 1 message(s):
  - [ID:1] Hello from server! This is message 1 (at 14:23:45)
...
```