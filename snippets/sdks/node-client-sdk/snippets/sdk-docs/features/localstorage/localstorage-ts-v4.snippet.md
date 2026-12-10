---
id: node-client-sdk/sdk-docs/features/localstorage/localstorage-ts-v4
sdk: node-client-sdk
kind: reference
lang: typescript
description: Local storage caching example for Node.js (client-side) (TypeScript).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only
---

```ts
import * as ld from '@launchdarkly/node-client-sdk';

const options: ld.LDOptions = { localStoragePath: './cache' };
const client = ld.createClient('example-client-side-id', context, options);
client.start();
```
