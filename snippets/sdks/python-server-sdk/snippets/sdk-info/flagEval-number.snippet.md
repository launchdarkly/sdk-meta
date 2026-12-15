---
id: python-server-sdk/sdk-info/flagEval-number
sdk: python-server-sdk
kind: flag-eval
lang: python
file: python-server-sdk/flagEval-number.txt
description: Flag evaluation example for python-server-sdk (number flag).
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
flag_value = ldclient.get().variation("featureKey", context, 0)

if flag_value == 1:
    pass  # TODO: Put your feature here
else:
    pass  # TODO: Put your fallback behavior here
```
