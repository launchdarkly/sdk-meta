---
id: js-client-sdk/sdk-info/init-env
sdk: js-client-sdk
kind: init
lang: javascript
file: js-client-sdk/init-env.txt
description: Client initialization snippet for js-client-sdk reading the client-side ID from an environment variable.
validation:
  scaffold: js-client-sdk/scaffolds/js-syntax-only
---

```javascript
// A context is who you're evaluating flags for. 'user' is built in, nothing to set up.
// It's set once here. When someone signs in, call identify() with their ID.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
const context = {
  kind: 'user',
  key: 'example-user-key'
};
// Reads your client-side ID from the LAUNCHDARKLY_CLIENT_SIDE_ID
// environment variable, so one build can run in every environment.
const client = createClient(process.env.LAUNCHDARKLY_CLIENT_SIDE_ID, context);
client.start();

const { status } = await client.waitForInitialization();

if (status === 'complete') {
  console.log('SDK successfully initialized!');
} else {
  console.error('Initialization failed');
}
```
