---
id: go-server-sdk/sdk-info/flagEval-json
sdk: go-server-sdk
kind: flag-eval
lang: go
file: go-server-sdk/flagEval-json.txt
description: Flag evaluation example for go-server-sdk (JSON flag).
validation:
  scaffold: go-server-sdk/scaffolds/go-syntax-only
---

```go
import (
	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
)

// Server-side SDKs take a context on every evaluation, not once at startup.
// In your app, build it in a helper from the signed-in user on each request.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
context := ldcontext.New("example-user-key")

// Evaluate the feature flag for this context.
flagValue, _ := ldClient.JSONVariation("featureKey", context, ldvalue.Null())

// Use the flag value to configure your feature
_ = flagValue // TODO: Put your feature here
```
