# Twilio Voice Flow

```mermaid
sequenceDiagram
    participant User
    participant Twilio
    participant Backend
    participant AI

    User->>Twilio: Calls number
    Twilio->>Backend: POST /webhook/voice
    Backend->>AI: Send transcript
    AI->>Backend: AI response text
    Backend->>Twilio: TwiML XML
    Twilio->>User: Plays voice response
```