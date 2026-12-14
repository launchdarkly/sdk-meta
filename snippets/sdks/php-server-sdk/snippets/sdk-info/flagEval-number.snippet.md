---
id: php-server-sdk/sdk-info/flagEval-number
sdk: php-server-sdk
kind: flag-eval
lang: php
file: php-server-sdk/flagEval-number.txt
description: Flag evaluation example for php-server-sdk (number flag).
validation:
  scaffold: php-server-sdk/scaffolds/php-syntax-only
---

```php
// Server-side SDKs take a context on every evaluation, not once at startup.
// In your app, build it in a helper from the signed-in user on each request.
// This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
$context = LaunchDarkly\LDContext::create('example-user-key');

// Evaluate the feature flag for this context.
$flagValue = $client->variation('featureKey', $context, 0);

if ($flagValue == 1) {
    // TODO: Put your feature here
} else {
    // TODO: Put your fallback behavior here
}
```
