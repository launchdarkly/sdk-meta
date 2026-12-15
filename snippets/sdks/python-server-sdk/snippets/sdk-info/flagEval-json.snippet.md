---
id: python-server-sdk/sdk-info/flagEval-json
sdk: python-server-sdk
kind: flag-eval
lang: python
file: python-server-sdk/flagEval-json.txt
description: Flag evaluation example for python-server-sdk (JSON flag).
validation:
  scaffold: python-server-sdk/scaffolds/python-syntax-only
---

```python
import ldclient
from ldclient import Context

# Server-side SDKs take a context on every evaluation, not once at startup.
# In your app, build it in a helper from the signed-in user on each request.
# This runs as-is. Before you roll out, replace the key with your signed-in user's ID.
context = Context.create("example-user-key")
flag_value = ldclient.get().variation("featureKey", context, {})

# Use the flag value to configure your feature
# TODO: Put your feature here
```
