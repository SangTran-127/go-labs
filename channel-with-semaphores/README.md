# Channel with Semaphores

A custom implementation of Go channels using semaphores, built to understand how channels work under the hood.

## Overview

This lab demonstrates a channel implementation using:
- **Semaphore** - A counting semaphore built with `sync.Cond` for goroutine synchronization
- **Channel[T]** - A generic channel that supports blocking send/receive operations

## Key Concepts

### Semaphore

The `Semaphore` struct provides:
- `Accquire()` - Blocks until a permit is available, then consumes one
- `Release()` - Returns a permit and signals a waiting goroutine

Uses `sync.Cond` for efficient goroutine waiting/waking.

### Channel[T]

A generic channel with:
- `capacity` semaphore - Controls how many items can be buffered (blocks senders when full)
- `size` semaphore - Tracks available items (blocks receivers when empty)
- `buffer` - Uses `container/list` for the underlying queue
- `mu` - Mutex for thread-safe buffer access

## How It Works

### Flow Diagram

```
Sender → capacity.Acquire() → Push to buffer → size.Release() → Receiver wakes
                                       ↓
Receiver ← capacity.Release() ← Pop from buffer ← size.Acquire() ← Receiver waits
```

### Zero Capacity Channel Flow

The diagram above illustrates a **zero capacity channel** where blocking occurs when the receiver arrives first. The implementation uses two semaphores to coordinate senders and receivers:

| Step | Actor | Action | Semaphore | Effect |
|------|-------|--------|-----------|--------|
| 1 | Receiver | `Release()` | Capacity | Signals available capacity |
| 2 | Receiver | `Acquire()` | Buffer Size | Blocks until message available (0) |
| 3 | Sender | `Acquire()` | Capacity | Consumes the available capacity |
| 4 | Sender | `Push` | Buffer | Stores message in queue |
| 5 | Sender | `Release()` | Buffer Size | Wakes blocked receiver |
| 6 | Receiver | Resumes | - | Awakened by signal |
| 7 | Receiver | `Pull` | Buffer | Removes message from queue |
| - | Receiver | `Release()` | Capacity | Restores capacity for next sender |

**Key insight:** The two-semaphore system creates a rendezvous point where:
- `capacity` semaphore controls how many slots are available for sending (starts at capacity, decrements on send, increments on receive)
- `size` semaphore tracks how many messages are ready for receiving (starts at 0, increments on send, decrements on receive)

## How Go Channels Are Actually Implemented

> The actual Go implementation of channels integrates with the **runtime scheduler** to improve performance. Unlike our implementation, it doesn't use a two-semaphore system to suspend goroutines. Instead, it uses **two linked lists** that store references to the suspended receiver and sender goroutines.
>
> The implementation also has a buffer to store any pending messages. When this buffer is full or the channel is synchronous, any new sender goroutine is suspended and queued in the **senders' list**. Conversely, when the buffer is empty, any new receiver goroutine is suspended and queued in the **receivers' list**.
>
> These lists are then used when a goroutine needs to be resumed. When a message becomes available, the first goroutine in the receivers' list is picked and resumed. When a new receiver becomes available, the first goroutine in the senders' list is resumed (if there is one). Unlike our implementation, this system ensures **fairness** amongst the suspended goroutines; the first goroutine that gets suspended will also be the first that gets resumed.
>
> The channel's source code can be found in Go's GitHub project under the runtime package: [`src/runtime/chan.go`](https://github.com/golang/go/blob/master/src/runtime/chan.go)

**Source:** *Learn Concurrent Programming with Go* by James Cutajar

## Files

| File | Description |
|------|-------------|
| `semaphore.go` | Semaphore implementation using sync.Cond |
| `channel.go` | Generic channel built on semaphores |
| `main.go` | Entry point (experimental) |

## Learning Goals

- Understand how channels coordinate goroutines
- Learn `sync.Cond` for condition-based synchronization
- Explore generic type parameters in Go
- See how blocking operations work in concurrent systems
