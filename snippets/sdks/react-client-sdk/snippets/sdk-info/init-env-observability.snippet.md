---
id: react-client-sdk/sdk-info/init-env-observability
sdk: react-client-sdk
kind: init
lang: tsx
file: react-client-sdk/init-env-observability.txt
description: Client initialization snippet for react-client-sdk with the observability and session replay plugins, reading the client-side ID from an environment variable.
validation:
  scaffold: react-client-sdk/scaffolds/react-syntax-only
---

```tsx
// Add the code below to the root of your React app.
import { createRoot } from 'react-dom/client';
import { createLDReactProvider, LDContext } from '@launchdarkly/react-sdk';
import Observability from '@launchdarkly/observability';
import SessionReplay from '@launchdarkly/session-replay';

function App() {
  return <div>Let your feature flags fly!</div>
}

// A context is who you're evaluating flags for. 'user' is built in, nothing to set up.
// It's set once here. When someone signs in, call identify() with their ID.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
const context: LDContext = {
  kind: 'user',
  key: 'example-user-key',
};

// Reads your client-side ID from the LAUNCHDARKLY_CLIENT_SIDE_ID
// environment variable, so one build can run in every environment.
// privacySetting 'strict' masks all text and inputs in session replays.
const LDReactProvider = createLDReactProvider(process.env.LAUNCHDARKLY_CLIENT_SIDE_ID, context, {
  ldOptions: {
    plugins: [
      new Observability(),
      new SessionReplay({ privacySetting: 'strict' }),
    ],
  },
});

createRoot(document.getElementById('root') as HTMLElement).render(
  <LDReactProvider>
    <App />
  </LDReactProvider>,
);
```
