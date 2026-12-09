---
id: node-client-sdk/sdk-docs/features/localstorage/localstorage-js-v4
sdk: node-client-sdk
kind: reference
lang: javascript
description: Local storage caching example for Node.js (client-side).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only
---

```js
import { createClient } from '@launchdarkly/node-client-sdk';

const options = { localStoragePath: './cache' };
const client = createClient('example-client-side-id', context, options);
client.start();
```
