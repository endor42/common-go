# Event Dispatcher System - Visual Diagrams

This document contains all visual diagrams for the Event Dispatcher system.

---

## 1. Approach Comparison: Broadcast vs Targeted

This diagram compares the two approaches for routing events to subscribers.

```mermaid
graph TB
    subgraph "Approach 1: Broadcast to All Subscribers"
        E1[Event Dispatched<br/>user.created]
        D1[Event Dispatcher]
        L1[Event Listener<br/>Redis/PubSub]
        S1A[User Subscriber]
        S1B[Email Subscriber]
        S1C[Analytics Subscriber]
        
        E1 --> D1
        D1 --> L1
        L1 -->|Sends to ALL| S1A
        L1 -->|Sends to ALL| S1B
        L1 -->|Sends to ALL| S1C
        S1A -->|Checks: user.*?| S1A_Process[Process Event]
        S1B -->|Checks: user.created?| S1B_Skip[Skip Event]
        S1C -->|Checks: analytics.*?| S1C_Skip[Skip Event]
        
        style S1B_Skip fill:#ffcccc
        style S1C_Skip fill:#ffcccc
    end
    
    subgraph "Approach 2: Targeted Subscription (RECOMMENDED)"
        E2[Event Dispatched<br/>user.created]
        D2[Event Dispatcher]
        L2[Event Listener<br/>Redis/PubSub]
        R2[Event Router]
        S2A[User Subscriber<br/>Subscribed to: user.*]
        S2B[Email Subscriber<br/>Subscribed to: user.created]
        S2C[Analytics Subscriber<br/>Subscribed to: analytics.*]
        
        E2 --> D2
        D2 --> L2
        L2 --> R2
        R2 -->|Pattern Match| S2A
        R2 -->|Pattern Match| S2B
        R2 -.->|No Match| S2C
        S2A --> S2A_Process[Process Event]
        S2B --> S2B_Process[Process Event]
        
        style S2A_Process fill:#ccffcc
        style S2B_Process fill:#ccffcc
    end
```

**Key Differences:**
- **Broadcast (Approach 1)**: Delivers event to ALL subscribers, they check if interested (wasteful)
- **Targeted (Approach 2)**: Router matches patterns, only delivers to interested subscribers (efficient)

---

## 2. Complete Architecture

End-to-end flow from event dispatch to processing.

```mermaid
graph TB
    subgraph "Producer Side (IAM Service)"
        H[Handler/Model<br/>CreateUser]
        ED[Event Dispatcher]
        EA1[Adapter: Redis]
        EA2[Adapter: PubSub]
        EA3[Adapter: Memory]
        
        H -->|1. Dispatch Event<br/>user.created| ED
        ED -->|2. Route to Adapter| EA1
        ED -.->|Config-based| EA2
        ED -.->|Local only| EA3
    end
    
    subgraph "Transport Layer"
        Redis[(Redis<br/>Pub/Sub)]
        PubSub[(Google<br/>PubSub)]
        Memory[(In-Memory<br/>Channel)]
        
        EA1 -->|Publish| Redis
        EA2 -.->|Publish| PubSub
        EA3 -.->|Send| Memory
    end
    
    subgraph "Consumer Side (Event Service)"
        LA1[Listener: Redis]
        LA2[Listener: PubSub]
        LA3[Listener: Memory]
        
        Redis -->|Subscribe| LA1
        PubSub -.->|Subscribe| LA2
        Memory -.->|Receive| LA3
        
        LA1 --> Router
        LA2 -.-> Router
        LA3 -.-> Router
        
        Router[Event Router<br/>Pattern Matching]
        
        Router -->|user.*| S1[UserSubscriber<br/>OnUserCreated<br/>OnUserUpdated]
        Router -->|user.created| S2[EmailSubscriber<br/>OnUserCreated]
        Router -->|*.created| S3[AuditSubscriber<br/>OnAnyCreated]
        Router -->|analytics.*| S4[AnalyticsSubscriber<br/>OnAnalyticsEvent]
        
        S1 --> P1[Process: Update Profile]
        S2 --> P2[Process: Send Welcome Email]
        S3 --> P3[Process: Log to Audit]
        S4 -.-> P4[Process: Track Metrics]
        
        style P1 fill:#ccffcc
        style P2 fill:#ccffcc
        style P3 fill:#ccffcc
    end
```

**Flow:**
1. Handler/Model dispatches event
2. EventDispatcher sends to configured adapter(s)
3. Adapter publishes to transport layer
4. Consumer's listener receives from transport
5. Router matches event to subscribers
6. Subscribers process the event

---

## 3. Performance Comparison

Impact of Broadcast vs Targeted approach on system resources.

```mermaid
graph LR
    subgraph "Approach 1: Broadcast (Less Efficient)"
        direction TB
        B1[100 Events/sec]
        B2[10 Subscribers]
        B3[1000 Messages Delivered]
        B4[800 Messages Ignored<br/>80% waste]
        B5[200 Messages Processed<br/>20% useful]

        B1 --> B2
        B2 --> B3
        B3 --> B4
        B3 --> B5

        style B4 fill:#ffcccc
    end

    subgraph "Approach 2: Targeted (Efficient)"
        direction TB
        T1[100 Events/sec]
        T2[Event Router<br/>Pattern Match]
        T3[250 Messages Delivered<br/>Targeted delivery]
        T4[0 Messages Ignored<br/>0% waste]
        T5[250 Messages Processed<br/>100% useful]

        T1 --> T2
        T2 --> T3
        T3 --> T4
        T3 --> T5

        style T5 fill:#ccffcc
        style T4 fill:#ccffcc
    end

    subgraph "Benefits of Targeted Approach"
        direction TB
        Ben1[75% Less Network Traffic]
        Ben2[Better Scalability]
        Ben3[Lower CPU Usage]
        Ben4[Easier Debugging]
        Ben5[Clearer Ownership]

        style Ben1 fill:#e6f3ff
        style Ben2 fill:#e6f3ff
        style Ben3 fill:#e6f3ff
        style Ben4 fill:#e6f3ff
        style Ben5 fill:#e6f3ff
    end
```

**Metrics:**
- Broadcast: 1000 messages, 800 wasted (80% waste)
- Targeted: 250 messages, 0 wasted (0% waste)
- **Result: 75% reduction in traffic**

---

## 4. Component Structure (Class Diagram)

Detailed class/interface relationships.

```mermaid
classDiagram
    class Event {
        +string Name
        +map[string]interface{} Payload
        +time.Time Timestamp
        +string CorrelationID
        +GetName() string
        +GetPayload() interface{}
        +GetMetadata() Metadata
    }

    class EventDispatcher {
        -[]Adapter adapters
        +Dispatch(event Event) error
        +RegisterAdapter(adapter Adapter)
    }

    class Adapter {
        <<interface>>
        +Publish(event Event) error
        +Subscribe(patterns []string) Channel
        +Close() error
    }

    class RedisAdapter {
        -redis.Client client
        -string channel
        +Publish(event Event) error
        +Subscribe(patterns []string) Channel
        +Close() error
    }

    class PubSubAdapter {
        -pubsub.Client client
        -string topic
        +Publish(event Event) error
        +Subscribe(patterns []string) Channel
        +Close() error
    }

    class MemoryAdapter {
        -chan Event channel
        +Publish(event Event) error
        +Subscribe(patterns []string) Channel
        +Close() error
    }

    class EventListener {
        -Adapter adapter
        -EventRouter router
        +Listen(ctx context.Context) error
        +RegisterSubscriber(subscriber)
        +Stop() error
    }

    class EventRouter {
        -map[pattern][]Subscriber registry
        +Register(pattern, subscriber)
        +Route(event Event) error
        +MatchPattern(event, pattern) bool
    }

    class Subscriber {
        <<interface>>
        +GetSubscribedEvents() []string
        +Handle(event Event) error
    }

    class UserSubscriber {
        -UserModel model
        +GetSubscribedEvents() []string
        +OnUserCreated(event Event)
        +OnUserUpdated(event Event)
        +Handle(event Event) error
    }

    class EmailSubscriber {
        -EmailService service
        +GetSubscribedEvents() []string
        +OnUserCreated(event Event)
        +Handle(event Event) error
    }

    EventDispatcher --> Adapter
    Adapter <|-- RedisAdapter
    Adapter <|-- PubSubAdapter
    Adapter <|-- MemoryAdapter
    EventListener --> Adapter
    EventListener --> EventRouter
    EventRouter --> Subscriber
    Subscriber <|-- UserSubscriber
    Subscriber <|-- EmailSubscriber
    Event --> EventDispatcher
    Event --> Subscriber
```

---

## 5. Sequence Diagram: Event Dispatch Flow

Step-by-step flow of dispatching and handling an event.

```mermaid
sequenceDiagram
    participant H as Handler
    participant D as Dispatcher
    participant A as RedisAdapter
    participant R as Redis
    participant L as Listener
    participant RT as Router
    participant S as Subscriber

    H->>D: Dispatch(user.created)
    D->>A: Publish(event)
    A->>R: PUBLISH events:user.created
    R-->>A: OK
    A-->>D: nil
    D-->>H: nil

    Note over L: Listening in background
    R->>L: Message: user.created
    L->>RT: Route(event)
    RT->>RT: Match patterns
    RT->>S: Handle(event)
    S->>S: OnUserCreated()
    S-->>RT: nil
    RT-->>L: nil
```

---

## 6. Pattern Matching Examples

Visual representation of how patterns match events.

```mermaid
graph LR
    subgraph "Event Names"
        E1[user.created]
        E2[user.updated]
        E3[user.deleted]
        E4[org.created]
        E5[profile.updated]
    end

    subgraph "Pattern: user.*"
        P1Match1[✓ user.created]
        P1Match2[✓ user.updated]
        P1Match3[✓ user.deleted]
        P1NoMatch1[✗ org.created]
        P1NoMatch2[✗ profile.updated]
    end

    subgraph "Pattern: *.created"
        P2Match1[✓ user.created]
        P2NoMatch1[✗ user.updated]
        P2NoMatch2[✗ user.deleted]
        P2Match2[✓ org.created]
        P2NoMatch3[✗ profile.updated]
    end

    style P1Match1 fill:#ccffcc
    style P1Match2 fill:#ccffcc
    style P1Match3 fill:#ccffcc
    style P2Match1 fill:#ccffcc
    style P2Match2 fill:#ccffcc
```

---

**Document Version:** 1.0.0
**Last Updated:** 2026-04-16

