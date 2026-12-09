---
id: node-client-sdk/sdk-docs/features/logging/logging-ts-v4
sdk: node-client-sdk
kind: reference
lang: ts
description: basicLogger debug-level configuration example for Node.js (client-side) (TypeScript).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only

---

```ts
import * as ld from '@launchdarkly/node-client-sdk';

const options: ld.LDOptions = { logger: ld.basicLogger({ level: 'debug' }) };

const client = ld.createClient('example-client-side-id', context, options);
client.start();

```
