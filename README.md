# Exponential_Backoff

A Go package that implements exponential backoff with jitter, automatic reset after a stable window, and context cancellation support.

## Installation

```bash
go get github.com/Srajan-Sanjay-Saxena/Exponential_Backoff/backoff
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Srajan-Sanjay-Saxena/Exponential_Backoff/backoff"
)

func main() {
	b := backoff.New(1*time.Second, 60*time.Second, 5*time.Minute)

	for {
		b.RecordStart()
		err := doWork()
		if err == nil {
			break
		}
		fmt.Println("retrying...")
		b.Wait(context.Background())
	}
}
```

## API

- `New(baseDelay, maxDelay, stableWindow)` — creates a new Backoff instance
- `RecordStart()` — records when the operation starts (used for stable window calculation)
- `Wait(ctx)` — waits for the current backoff duration, then doubles it (respects context cancellation)
- `Reset()` — resets the delay back to baseDelay

## Features

- Exponential delay doubling up to a configurable max
- 20% jitter to avoid thundering herd
- Auto-reset when the process has been running longer than the stable window
- Context-aware — cancels wait if context is done

## Running Tests

```bash
go test ./backoff/
```
