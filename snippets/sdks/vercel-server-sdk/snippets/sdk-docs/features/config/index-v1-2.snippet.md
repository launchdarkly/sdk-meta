---
id: vercel-server-sdk/sdk-docs/features/config/index-v1-2
sdk: vercel-server-sdk
kind: reference
lang: typescript
description: SDK configuration example for Vercel.
validation:
  scaffold: vercel-server-sdk/scaffolds/vercel-syntax-only

---

```typescript
import { createClient } from '@vercel/global-config';
import { BasicLogger, init, LDOptions } from '@launchdarkly/vercel-server-sdk';

const globalConfigClient = createClient(process.env.GLOBAL_CONFIG ?? process.env.EDGE_CONFIG);

const options: LDOptions = {
  logger: new BasicLogger({ destination: console.log }),
  sendEvents: true, // default is false
};

client = init('example-client-side-id', globalConfigClient, options);
```
