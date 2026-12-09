---
id: node-client-sdk/sdk-info/init
sdk: node-client-sdk
kind: init
lang: javascript
file: node-client-sdk/init.txt
description: Client initialization snippet for node-client-sdk.
validation:
  scaffold: node-client-sdk/scaffolds/init-runner
  placeholders:
    YOUR_CLIENT_SIDE_ID: LAUNCHDARKLY_CLIENT_SIDE_ID
---

```javascript
import { createClient } from '@launchdarkly/node-client-sdk';

// A "context" is a data object representing users, devices, organizations, and other entities.
const context = {
  kind: 'user',
  key: 'EXAMPLE_CONTEXT_KEY',
};

// This is your client-side ID.
const client = createClient('YOUR_CLIENT_SIDE_ID', context);
client.start();

const result = await client.waitForInitialization({ timeout: 5 });
if (result.status === 'complete') {
  // Initialization succeeded
} else if (result.status === 'failed') {
  console.error('Initialization failed:', result.error);
} else {
  // Initialization did not complete before the timeout
}
```
