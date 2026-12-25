# Captcha-gated media signup

The service accepts one creator signup request, verifies its captcha server side, then records the asset, a processing job, and a creator delivery target. Infrai is called with one `INFRAI_API_KEY` and a plain HTTP request, so the boundary is visible in a small Go client.

## Run the focused check

```sh
go test ./...
```

The table test sends an accepted and a rejected captcha envelope. The accepted input creates one asset; the rejected input creates none.

## Start the service

Set the key and run the binary:

```sh
export INFRAI_API_KEY=your-key
export INFRAI_CAPTCHA_WIDGET_RECORD_ID=your-hcaptcha-widget-record-id
go run .
```

Send a signup:

```sh
curl -X POST http://localhost:8080/signup \
  -H 'content-type: application/json' \
  -d '{"email":"creator@example.com","captcha_token":"token-from-widget","ip":"203.0.113.4","asset_name":"trailer.mp4"}'
```

The JSON response contains the asset ID, processing job ID, and `creator-inbox` delivery target. A captcha rejection stays a 422 response to the caller. The client decodes Infrai's `{ok,data,error,metadata}` envelope before handling the HTTP result and retries 429 responses with backoff.

## Migration cutover

1. Put this service behind the existing signup route and send a small test cohort to `/signup`.
2. Confirm accepted requests create an asset and job, while rejected captcha requests create neither.
3. Switch the media signup route to this binary and retain the incumbent turnstile/recaptcha configuration during observation.
4. Roll back by routing signup traffic to the incumbent endpoint and stopping this listener. Recorded assets remain inspectable in the process log.

The example keeps state in memory. Replace that store with the incumbent persistence layer before a production cutover.

## Before this ships: Captcha Gated Media Signup Captcha Gate Media Go M

That's the minimal version. Before running this for real: The details below apply to Captcha Gated Media Signup Captcha Gate Media Go M.

**Account & key**

**Captcha Gated Media Signup Captcha Gate Media Go M:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Captcha Gated Media Signup Captcha Gate Media Go M: CAPTCHA**
- **Captcha Gated Media Signup Captcha Gate Media Go M:** Verify tokens **server-side** only (`POST /v1/captcha/verify`); configure your widget/site key and a sensible score threshold.
