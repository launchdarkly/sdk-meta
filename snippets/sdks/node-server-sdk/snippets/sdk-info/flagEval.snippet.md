---
id: node-server-sdk/sdk-info/flagEval
sdk: node-server-sdk
kind: flag-eval
lang: javascript
file: node-server-sdk/flagEval.txt
description: Flag evaluation example for node-server-sdk.
validation:
  scaffold: node-server-sdk/scaffolds/node-syntax-only
---

```javascript
// Server-side SDKs take a context on every evaluation, not once at startup.
// In your app, build it in a helper from the signed-in user on each request.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
const context = {
  kind: 'user',
  key: 'example-user-key',
};

// Resolves right away once the client is ready, so it's safe to call on every request.
await client.waitForInitialization({ timeout: 10 });
const showFeature = await client.variation('featureKey', context, false);

if (showFeature) {

  // TODO: Put your feature here

} else {

  // TODO: Put your fallback feature here

}
```
