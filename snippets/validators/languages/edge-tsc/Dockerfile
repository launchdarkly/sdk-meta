# Build context is `validators/`. See validators/languages/python/Dockerfile
# for the rationale.
#
# Type-checking TypeScript validator for the edge SDK reference-page doc
# fragments (akamai, cloudflare, fastly, vercel). Unlike the parse-only
# `edge-ts` validator, this one pre-installs the real edge SDK packages
# plus each edge runtime's ambient type packages and runs `tsc --noEmit`
# with full module resolution and type-checking, so a fragment that calls
# the SDK with the wrong method name or argument shape fails. Edge SDKs
# run in edge runtimes (Workers, Compute@Edge, EdgeWorkers, Vercel Edge)
# that can't execute against a live LD environment in CI, so type-checking
# against the real published types is the strongest validation available.
ARG NODE_BOOKWORM_SLIM_IMAGE
FROM ${NODE_BOOKWORM_SLIM_IMAGE}

COPY shared/versions/npm.env /versions/npm.env
RUN . /versions/npm.env && npm install -g npm@"$NPM_VERSION" \
 && printf 'min-release-age=3\nmin-release-age-exclude[]=@launchdarkly/*\nmin-release-age-exclude[]=launchdarkly-*\nmin-release-age-exclude[]=highlight.run\n' > /root/.npmrc

# Pin so the validator is reproducible; bump for newer TS syntax support.
ARG EDGE_TSC_TYPESCRIPT_VERSION
ARG LD_AKAMAI_EDGEKV_SDK_VERSION
ARG LD_CLOUDFLARE_SDK_VERSION
ARG LD_FASTLY_SDK_VERSION
ARG LD_VERCEL_SDK_VERSION
ARG LD_JS_SERVER_SDK_COMMON_VERSION
ARG LD_OPENFEATURE_CLOUDFLARE_VERSION
ARG OPENFEATURE_SERVER_SDK_VERSION

WORKDIR /opt/edge-tsc
# --legacy-peer-deps: the four edge SDKs pin overlapping ranges of the
# shared js-server-sdk-common peer at slightly different versions; we only
# need each package's published .d.ts on disk for type-checking, so a
# lenient install is fine.
RUN npm init -y >/dev/null 2>&1 \
    && npm install --no-audit --no-fund --no-progress --legacy-peer-deps \
        typescript@${EDGE_TSC_TYPESCRIPT_VERSION} \
        @launchdarkly/akamai-server-edgekv-sdk@${LD_AKAMAI_EDGEKV_SDK_VERSION} \
        @launchdarkly/cloudflare-server-sdk@${LD_CLOUDFLARE_SDK_VERSION} \
        @launchdarkly/fastly-server-sdk@${LD_FASTLY_SDK_VERSION} \
        @launchdarkly/vercel-server-sdk@${LD_VERCEL_SDK_VERSION} \
        @launchdarkly/js-server-sdk-common@${LD_JS_SERVER_SDK_COMMON_VERSION} \
        @launchdarkly/openfeature-cloudflare-server@${LD_OPENFEATURE_CLOUDFLARE_VERSION} \
        @openfeature/server-sdk@${OPENFEATURE_SERVER_SDK_VERSION} \
        @vercel/global-config \
        @cloudflare/workers-types \
        @fastly/js-compute \
        @types/node

WORKDIR /work
COPY shared /harness-shared
COPY languages/edge-tsc/harness /harness
ENTRYPOINT ["/harness/run.sh"]
