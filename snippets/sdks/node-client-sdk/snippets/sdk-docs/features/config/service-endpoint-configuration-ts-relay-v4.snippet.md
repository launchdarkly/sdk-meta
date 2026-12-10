---
id: node-client-sdk/sdk-docs/features/config/service-endpoint-configuration-ts-relay-v4
sdk: node-client-sdk
kind: reference
lang: typescript
description: Service endpoint configuration example for Node.js (client-side).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only

---

```ts
import * as ld from '@launchdarkly/node-client-sdk';

const options: ld.LDOptions = {
  streamUri: 'https://your-relay-proxy.com:8030',
  baseUri: 'https://your-relay-proxy.com:8030',
  eventsUri: 'https://your-relay-proxy.com:8030',
};
```
