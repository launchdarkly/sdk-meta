---
id: js-client-sdk/sdk-docs/hide-sensitive-information-in-page-urls-redact-part-of-the-url-javascript
sdk: js-client-sdk
kind: reference
lang: javascript
description: "Redact part of the URL with eventUrlTransformer in section \"Hide sensitive information in page URLs\""
validation:
  scaffold: js-client-sdk/scaffolds/js-syntax-only
---

```js
eventUrlTransformer: (url) => url.replace('secret-value', 'redacted')
```
