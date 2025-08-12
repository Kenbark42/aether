# Aether Daemon Architecture

## Overview

Aetherd is a privileged system daemon that collects telemetry via eBPF, analyzes it using AI, and optimizes system behavior through kernel APIs. It runs as a single process with multiple internal components communicating via channels.

## Core Components

### 1. Telemetry Collector
- Manages eBPF programs (process monitor, I/O tracker, network monitor)
- Consumes events from ring buffers
- Performs initial aggregation and filtering
- Forwards structured telemetry to the Analysis Engine

### 2. Analysis Engine
- Maintains system state model
- Detects patterns and anomalies
- Prepares context for AI inference
- Implements rate limiting and batching

### 3. AI Inference Service
- Manages LLM model loading and inference
- Processes telemetry context into decisions
- Implements multiple inference strategies:
  - Fast path: Small model (7B) for real-time decisions
  - Slow path: Large model (70B) for complex analysis
  - Offline: Batch analysis and learning

### 4. Policy Engine
- Validates AI recommendations against safety rules
- Implements gradual rollout of changes
- Maintains audit log of all decisions
- Provides kill switch for emergency override

### 5. Control Actuator
- Executes approved system changes
- Interfaces with kernel subsystems:
  - cgroups v2 for resource limits
  - scheduler hints via sched_setattr
  - I/O priorities via ioprio_set
  - Memory advice via madvise
- Monitors effect of changes

### 6. API Server
- gRPC/REST interface for aetherctl
- WebSocket for real-time monitoring
- Metrics endpoint for Prometheus
- Natural language interface

## Data Flow

```
eBPF Events → Ring Buffer → Telemetry Collector → Analysis Engine
                                                           ↓
Control Actuator ← Policy Engine ← AI Inference ← Context Builder
        ↓
System Changes (cgroups, scheduler, I/O)
```

## Communication Protocol

### Internal Communication
- Components communicate via Go channels
- Protobuf for message serialization
- Ring buffers for high-frequency data

### External APIs

#### gRPC Service Definition
```proto
service AetherDaemon {
  // Status and monitoring
  rpc GetStatus(Empty) returns (DaemonStatus);
  rpc StreamTelemetry(TelemetryRequest) returns (stream TelemetryEvent);
  
  // Control
  rpc SetPolicy(PolicyUpdate) returns (PolicyResponse);
  rpc ExecuteCommand(Command) returns (CommandResponse);
  
  // Natural language
  rpc Chat(ChatRequest) returns (ChatResponse);
}
```

## Configuration

### Config File Format (YAML)
```yaml
daemon:
  log_level: info
  telemetry_buffer_size: 16MB
  
ai:
  model_path: /opt/aether/models/llama-7b.gguf
  inference_threads: 4
  context_size: 4096
  
policy:
  enable_scheduler_hints: true
  enable_memory_advice: true
  enable_io_optimization: true
  safety_mode: conservative
  
telemetry:
  process_monitoring: true
  io_monitoring: true
  network_monitoring: false
```

## Security Model

1. **Privileged Daemon**: Runs as root with CAP_SYS_ADMIN
2. **Sandboxed AI**: Inference runs in isolated process
3. **Policy Enforcement**: All changes validated against rules
4. **Audit Trail**: Every decision logged with rationale
5. **Emergency Stop**: Kill switch disables all AI actions

## Performance Targets

- Telemetry ingestion: < 1μs per event
- Fast path inference: < 100ms
- Policy decision: < 10ms
- Control actuation: < 5ms
- Memory usage: < 1GB (excluding AI model)

## Failure Modes

1. **eBPF Load Failure**: Graceful degradation
2. **AI Model Crash**: Fallback to rule-based policies
3. **Memory Pressure**: Reduce telemetry retention
4. **Policy Violation**: Log and reject change
5. **System Overload**: Automatic backoff

## Development Phases

### Phase 1: Core Daemon (Current)
- Basic telemetry collection
- Simple policy engine
- Process optimization focus

### Phase 2: AI Integration
- LLM inference pipeline
- Context building
- Natural language interface

### Phase 3: Advanced Control
- Scheduler optimization
- Memory management
- I/O prediction

### Phase 4: Self-Learning
- Reinforcement learning
- Performance feedback loop
- Autonomous optimization