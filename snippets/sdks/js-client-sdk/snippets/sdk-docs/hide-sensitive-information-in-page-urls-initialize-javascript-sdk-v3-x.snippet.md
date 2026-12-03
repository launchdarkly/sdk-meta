---
id: js-client-sdk/sdk-docs/hide-sensitive-information-in-page-urls-initialize-javascript-sdk-v3-x
sdk: js-client-sdk
kind: reference
lang: javascript
description: "Initialize with eventUrlTransformer, JavaScript SDK v3.x in section \"Hide sensitive information in page URLs\""
validation:
  scaffold: js-client-sdk/scaffolds/js-syntax-only
---

```js
const client = LDClient.initialize('example-client-side-id', context, {
  eventUrlTransformer: () => ''
});
```
