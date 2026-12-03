---
id: js-client-sdk/sdk-docs/hide-sensitive-information-in-page-urls-initialize-javascript-sdk-v4-x
sdk: js-client-sdk
kind: reference
lang: javascript
description: "Initialize with eventUrlTransformer, JavaScript SDK v4.x in section \"Hide sensitive information in page URLs\""
validation:
  scaffold: js-client-sdk/scaffolds/js-syntax-only
---

```js
import { createClient } from '@launchdarkly/js-client-sdk';

const client = createClient('example-client-side-id', context, {
  eventUrlTransformer: () => ''
});

client.start();
```
