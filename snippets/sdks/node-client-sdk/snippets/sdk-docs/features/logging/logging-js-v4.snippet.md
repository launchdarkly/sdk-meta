---
id: node-client-sdk/sdk-docs/features/logging/logging-js-v4
sdk: node-client-sdk
kind: reference
lang: javascript
description: basicLogger debug-level configuration example for Node.js (client-side) (JavaScript).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only

---

```javascript
import { basicLogger, createClient } from '@launchdarkly/node-client-sdk';

const options = {
  logger: basicLogger({
    level: 'debug',
  }),
};

const client = createClient('example-client-side-id', context, options);
client.start();

```
