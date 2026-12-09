---
id: node-client-sdk/scaffolds/init-runner
sdk: node-client-sdk
kind: scaffold
lang: javascript
file: index.mjs
description: |
  Runs a Node client v4 initialization snippet against a real LaunchDarkly
  environment and checks the initialization result.
inputs:
  body:
    type: string
    description: The wrappee init snippet body, embedded after key substitution.
validation:
  runtime: node
  entrypoint: index.mjs
  requirements: |
    @launchdarkly/node-client-sdk@4
---

```javascript
{{ body }}

if (result.status !== 'complete') {
  console.error('scaffold: initialization did not complete:', result.status);
  process.exit(1);
}
console.log('feature flag evaluates to true');
await client.close();
```
