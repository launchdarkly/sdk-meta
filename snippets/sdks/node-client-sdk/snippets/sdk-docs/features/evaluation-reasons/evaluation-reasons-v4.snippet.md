---
id: node-client-sdk/sdk-docs/features/evaluation-reasons/evaluation-reasons-v4
sdk: node-client-sdk
kind: reference
lang: javascript
description: Flag evaluation reason example for Node.js (client-side).
validation:
  scaffold: node-client-sdk/scaffolds/node-client-syntax-only

---

```javascript
import { createClient } from '@launchdarkly/node-client-sdk';

const options = { withReasons: true };
const client = createClient('example-client-side-id', context, options);
await client.start({ timeout: 5 });

const detail = client.variationDetail('example-flag-key', false);

const value = detail.value;
const index = detail.variationIndex;
const reason = detail.reason;
```
