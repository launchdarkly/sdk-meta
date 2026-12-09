---
id: vue-client-sdk/sdk-info/init-env-observability
sdk: vue-client-sdk
kind: init
lang: javascript
file: vue-client-sdk/init-env-observability.txt
description: |
  Client initialization snippet for vue-client-sdk with the observability
  and session replay plugins, reading the client-side ID from an
  Vite environment variable. Not validated: requires the app's build-time environment.
---

```javascript
// Add the code below to your main.js file.
import { createApp } from 'vue';
import App from './App.vue';
import { LDVuePlugin } from '@launchdarkly/vue-client-sdk';
import Observability from '@launchdarkly/observability';
import SessionReplay from '@launchdarkly/session-replay';

const app = createApp(App);

// A "context" is a data object representing users, devices, organizations, and other entities.
const context = {
  kind: 'user',
  key: 'EXAMPLE_CONTEXT_KEY',
  name: 'Sandy',
};

// Vite reads VITE_LAUNCHDARKLY_CLIENT_SIDE_ID from your environment at build time.
// privacySetting 'strict' masks all text and inputs in session replays.
app.use(LDVuePlugin, {
  clientSideID: import.meta.env.VITE_LAUNCHDARKLY_CLIENT_SIDE_ID,
  context: context,
  ldOptions: {
    plugins: [
      new Observability(),
      new SessionReplay({ privacySetting: 'strict' }),
    ],
  },
});

app.mount('#app');
```
