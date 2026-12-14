---
id: go-server-sdk/sdk-info/flagEval-number
sdk: go-server-sdk
kind: flag-eval
lang: go
file: go-server-sdk/flagEval-number.txt
description: Flag evaluation example for go-server-sdk (number flag).
validation:
  scaffold: go-server-sdk/scaffolds/go-syntax-only
---

```go
import (
	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
)

// Server-side SDKs take a context on every evaluation, not once at startup.
// In your app, build it in a helper from the signed-in user on each request.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
context := ldcontext.New("example-user-key")

// Evaluate the feature flag for this context.
flagValue, _ := ldClient.Float64Variation("featureKey", context, 0)

if flagValue == 1 {
	// TODO: Put your feature here
} else {
	// TODO: Put your fallback behavior here
}
```
