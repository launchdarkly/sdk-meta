---
id: apex-server-sdk/sdk-docs/features/relay-proxy-config/proxy-mode/proxy-mode
sdk: apex-server-sdk
kind: reference
lang: bash
description: Proxy mode configuration example for the Apex bridge.

---

```bash
cd bridge && go build .

# other required export statements...

export LD_BASE_URI='https://your-relay-proxy.com:8030'
export LD_STREAM_URI='https://your-relay-proxy.com:8030'
export LD_EVENTS_URI='https://your-relay-proxy.com:8030'

./bridge
```
