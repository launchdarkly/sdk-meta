---
id: java-server-sdk/sdk-info/flagEval-string
sdk: java-server-sdk
kind: flag-eval
lang: java
file: java-server-sdk/flagEval-string.txt
description: Flag evaluation example for java-server-sdk (string flag).
validation:
  scaffold: java-server-sdk/scaffolds/java-syntax-only
---

```java
// Server-side SDKs take a context on every evaluation, not once at startup.
// In your app, build it in a helper from the signed-in user on each request.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
final LDContext context = LDContext.create("example-user-key");

// Evaluate the feature flag for this context.
String flagValue = client.stringVariation("featureKey", context, "fallback-value");

if (flagValue.equals("example-variation-value")) {

    // TODO: Put your feature here

} else {

    // TODO: Put your fallback behavior here

}
```
