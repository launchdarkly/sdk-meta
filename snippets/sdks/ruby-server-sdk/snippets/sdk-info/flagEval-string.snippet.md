---
id: ruby-server-sdk/sdk-info/flagEval-string
sdk: ruby-server-sdk
kind: flag-eval
lang: ruby
file: ruby-server-sdk/flagEval-string.txt
description: Flag evaluation example for ruby-server-sdk (string flag).
validation:
  scaffold: ruby-server-sdk/scaffolds/ruby-syntax-only
---

```ruby
# Server-side SDKs take a context on every evaluation, not once at startup.
# In your app, build it in a helper from the signed-in user on each request.
# This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
context = LaunchDarkly::LDContext.with_key('example-user-key')

# Evaluate the feature flag for this context.
flag_value = client.variation('featureKey', context, 'fallback-value')

if flag_value == 'example-variation-value'
  # TODO: Put your feature here
else
  # TODO: Put your fallback behavior here
end
```
