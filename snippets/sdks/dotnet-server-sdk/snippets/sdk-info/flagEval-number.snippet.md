---
id: dotnet-server-sdk/sdk-info/flagEval-number
sdk: dotnet-server-sdk
kind: flag-eval
lang: csharp
file: dotnet-server-sdk/flagEval-number.txt
description: Flag evaluation example for dotnet-server-sdk (number flag).
validation:
  scaffold: dotnet-server-sdk/scaffolds/csharp-syntax-only
---

```csharp
using LaunchDarkly.Sdk;

// Server-side SDKs take a context on every evaluation, not once at startup.
// In your app, build it in a helper from the signed-in user on each request.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
var context = Context.New("example-user-key");

// Evaluate the feature flag for this context.
double flagValue = client.DoubleVariation("featureKey", context, 0);

if (flagValue == 1) {
    // TODO: Put your feature here
} else {
    // TODO: Put your fallback behavior here
}
```
