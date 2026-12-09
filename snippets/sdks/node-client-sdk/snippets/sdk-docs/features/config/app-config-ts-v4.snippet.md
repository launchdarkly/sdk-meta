---
id: node-client-sdk/sdk-docs/features/config/app-config-ts-v4
sdk: node-client-sdk
kind: reference
lang: typescript
description: Application metadata configuration example for Node.js (client-side).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only

---

```ts
import * as ld from '@launchdarkly/node-client-sdk';

const options: ld.LDOptions = {
  applicationInfo: {
    id: "authentication-service",
    version: "1.0.0"
  }
};
const client = ld.createClient('example-client-side-id', context, options);
client.start();
```
