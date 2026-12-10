---
id: node-client-sdk/sdk-docs/features/config/app-config-js-v4
sdk: node-client-sdk
kind: reference
lang: javascript
description: Application metadata configuration example for Node.js (client-side).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only

---

```js
import { createClient } from '@launchdarkly/node-client-sdk';

const options = {
  applicationInfo: {
    id: "authentication-service",
    version: "1.0.0"
  }
};

const client = createClient('example-client-side-id', context, options);
client.start();
```
