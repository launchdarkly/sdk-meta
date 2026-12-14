---
id: vue-client-sdk/sdk-info/init-env
sdk: vue-client-sdk
kind: init
lang: javascript
file: vue-client-sdk/init-env.txt
description: |
  Client initialization snippet for vue-client-sdk reading the client-side ID
  from a Vite environment variable. Not validated: requires the app's build-time environment.
---

```javascript
// Add the code below to your main.js file.
import { createApp } from 'vue';
import App from './App.vue';
import { LDVuePlugin } from '@launchdarkly/vue-client-sdk';

const app = createApp(App);

// A context is who you're evaluating flags for. 'user' is built in, nothing to set up.
// It's set once here. When someone signs in, call identify() with their ID.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
const context = {
  kind: 'user',
  key: 'example-user-key',
};

// Vite reads VITE_LAUNCHDARKLY_CLIENT_SIDE_ID from your environment at build time.
app.use(LDVuePlugin, {
  clientSideID: import.meta.env.VITE_LAUNCHDARKLY_CLIENT_SIDE_ID,
  context: context
});

app.mount('#app');
```
