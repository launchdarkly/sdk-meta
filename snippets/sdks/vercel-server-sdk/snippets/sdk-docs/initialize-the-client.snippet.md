---
id: vercel-server-sdk/sdk-docs/initialize-the-client
sdk: vercel-server-sdk
kind: reference
lang: javascript
file: vercel-server-sdk/sdk-docs/initialize-the-client.ts
description: "Vercel edge SDK in section \"Initialize the client\""
validation:
  scaffold: vercel-server-sdk/scaffolds/edge-vercel-init-runner
---

```js
const globalConfigClient = createClient(process.env.GLOBAL_CONFIG ?? process.env.EDGE_CONFIG)
const ldClient = init('example-client-side-id', globalConfigClient)

await ldClient.waitForInitialization()
```
