# TODO: add ULTRA_HD / QUAD_HD (1440p60, 2160p) quality support

Goal: let the downloader fetch the high-res variants (1440p60 "source", and 2160p
when a broadcaster pushes it) that Twitch geo-gates behind `maximum_resolution`.

## Saved examples (captured 2026-12-02, channel `joe_bartolozzi`)

- `docs/ultrahd/master.m3u8`          — master playlist WITH the 1440p60 variant unlocked
- `docs/ultrahd/variant-1440p60.m3u8` — the 1440p60 media playlist (segment list)
- `docs/ultrahd/urls.txt`             — the full master + resolved variant URLs

NOTE: the token in the master URL is expired now (`expires` is in the past). The
m3u8 bodies are the durable part — use them to write/verify the parser. To pull
fresh bytes, mint a new token (see "How it works" below).

---

## How it actually works (verified, not guessed)

1. **The resolution cap lives inside the signed `token`**, minted by GQL
   `PlaybackAccessToken`. usher validates `sig` over the token, so you CANNOT edit
   `FULL_HD`->`ULTRA_HD` locally — the signature breaks. The cap is decided server
   side from the IP + login of the GQL request.

2. **Two independent gates** on the high-res tiers (from the token reasons):
   - `AUTHZ_GEO`           -> clears only with a beta-region IP (Germany confirmed).
   - `AUTHZ_NOT_LOGGED_IN` -> clears only by sending `Authorization: OAuth <token>`.
   Need BOTH cleared. Login-alone (Serbia) still caps at 720p — verified in browser.
   => mint the token from a German IP AND logged in.

3. **Only the GQL token mint needs the German IP.** Verified: usher master, the
   media playlist (`*.playlist.ttvnw.net`), and the segments (`*.cloudfront.hls.ttvnw.net`)
   all served fine to the Serbian IP with a German-minted token (HTTP 200,
   `USER-COUNTRY=RS`). So proxy ONLY the token request; stream everything else direct.

4. **Deterministic per-channel check (does proxying even help this stream?)**
   The TOKEN's `maximum_resolution_reasons` is useless here — it says `AUTHZ_GEO`
   for EVERY channel from Serbia, even 1080p-only streamers.
   The real signal is in the MASTER, fetched from Serbia with `include_unavailable=true`:
   the `#EXT-X-SESSION-DATA:DATA-ID="com.amazon.ivs.unavailable-media"` tag holds a
   base64 JSON array of withheld variants. If an entry has `AUTHZ_GEO` in
   `AUTHORIZATION_REASONS` -> that resolution exists and geo is blocking it -> proxy helps.
   No such entry -> broadcaster maxes at what you already get -> don't bother.
   (Discriminates correctly: joe/shroud/summit1g show geo-blocked 1440p60; hasanabi/xqc/jynxzi/tarik do not.)

---

## Key lines in the examples

Master — the unlocked source variant (see `docs/ultrahd/master.m3u8`):

    #EXT-X-STREAM-INF:BANDWIDTH=4731966,RESOLUTION=2560x1440,CODECS="avc1.640033,mp4a.40.2",FRAME-RATE=60.000,STABLE-VARIANT-ID="1440p60",IVS-NAME="1440p60",IVS-VARIANT-SOURCE="source"
    https://euc13.playlist.ttvnw.net/v1/playlist/....m3u8

Full ladder in this capture: 1440p60(source), 720p60, 480p, 360p, 160p, audio_only.
Note `IVS-VARIANT-SOURCE="source"` vs `"transcode"` — the source is the broadcaster's
raw encode; its resolution/fps vary per stream (could be 2160p elsewhere).

Variant — media playlist (see `docs/ultrahd/variant-1440p60.m3u8`): standard
`#EXTINF` + segment URLs on `*.cloudfront.hls.ttvnw.net/v1/segment/...ts?dna=...`.
Already compatible with the existing segment downloader.

---

## Implementation checklist

- [ ] **Quality table** (`pkg/twitch/usher/usher.go` `qualityFormats`): add
      `1440p60` (2560x1440, 60) and `2160p60` (3840x2160, 60). Decide what
      `chunked`/`source` should alias to — currently it hard-maps to `1080p60`,
      which silently caps the source. It should follow the actual
      `IVS-VARIANT-SOURCE="source"` variant instead.
- [ ] **Parser**: confirm `m3u8.Master([]byte)` reads `RESOLUTION`, `FRAME-RATE`,
      `IVS-NAME`, `IVS-VARIANT-SOURCE` from `#EXT-X-STREAM-INF`. Drive the test off
      `docs/ultrahd/master.m3u8`. Make sure a 2560x1440 entry round-trips.
- [ ] **Quality selection / CLI**: accept `1440p60` / `2160p60` (and keep
      `best`/`source` picking the top available, not a fixed 1080p).
- [ ] **unavailable-media detector**: parse the base64 session-data blob, expose
      "has a geo-blocked higher variant?" so we can decide whether to proxy.
- [ ] **Token mint path**: route ONLY the GQL `PlaybackAccessToken` request through
      an optional proxy (http/https/socks5 via `http.Transport.Proxy`) AND attach
      `Authorization: OAuth <user token>`. Keep the direct client for usher+segments.
      Wrap the proxied transport in `httputil.NewBrowserTransport` so headers match.
- [ ] (free proxy) no paid infra: e.g. a free German browser VPN to grab the token,
      or `ssh -D` to any German box if one is available. Proxy only carries a few KB.
- [ ] **Confirm login is required**: on a logged-in Serbia session, re-check the
      1440p `unavailable-media` reasons — if they drop to just `[AUTHZ_GEO]`, login
      is independently needed (expected).

---

## ACTUAL captured data / responses (channel `joe_bartolozzi`, 2026-12-02)

### A) GQL `PlaybackAccessToken` response — SERBIA, anonymous (RESTRICTED)

Raw GQL shape:

```json
{"data":{"streamPlaybackAccessToken":{"value":"<token-json-string>","signature":"7c14c7be8943166448a6ce24b9fb2bec01fea032","__typename":"PlaybackAccessToken"}}}
```

`value` decoded (the token JSON that gets signed) — note `user_id:null`, cap `FULL_HD`:

```json
{"adblock":false,"authorization":{"forbidden":false,"reason":""},"blackout_enabled":false,"channel":"joe_bartolozzi","channel_id":563908141,"chansub":{"restricted_bitrates":[],"view_until":1924905600},"ci_gb":false,"geoblock_reason":"","device_id":null,"expires":1796169130,"extended_history_allowed":false,"game":"","hide_ads":false,"https_required":true,"mature":false,"notification_id":null,"partner":false,"platform":"web","player_type":"site","private":{"allowed_to_view":true},"privileged":false,"role":"","server_ads":true,"show_ads":true,"subscriber":false,"turbo":false,"user_id":null,"user_ip":"109.245.135.140","version":3,"maximum_resolution":"FULL_HD","maximum_video_bitrate_kbps":12500,"maximum_resolution_reasons":{"QUAD_HD":["AUTHZ_GEO","AUTHZ_NOT_LOGGED_IN"],"ULTRA_HD":["AUTHZ_GEO","AUTHZ_NOT_LOGGED_IN"]},"maximum_video_bitrate_kbps_reasons":["AUTHZ_DISALLOWED_BITRATE"]}
```

### B) GQL token — GERMANY, logged in (UNLOCKED)

`value` decoded — note `user_id:972597583`, `user_ip` German, cap `ULTRA_HD`, empty reasons:

```json
{"adblock":false,"authorization":{"forbidden":false,"reason":""},"blackout_enabled":false,"channel":"joe_bartolozzi","channel_id":563908141,"chansub":{"restricted_bitrates":[],"view_until":1924905600},"ci_gb":false,"geoblock_reason":"","device_id":"cb159312342e44e692fdc1706fdad3a4","expires":1796173040,"extended_history_allowed":false,"game":"","hide_ads":false,"https_required":true,"mature":false,"notification_id":null,"partner":false,"platform":"web","player_type":"site","private":{"allowed_to_view":true},"privileged":false,"role":"","server_ads":true,"show_ads":true,"subscriber":false,"turbo":false,"user_id":972597583,"user_ip":"63.245.219.12","version":3,"maximum_resolution":"ULTRA_HD","maximum_video_bitrate_kbps":12500,"maximum_resolution_reasons":{},"maximum_video_bitrate_kbps_reasons":["AUTHZ_DISALLOWED_BITRATE"]}
```

### C) The detection signal — `unavailable-media` decoded

From a SERBIA fetch (`include_unavailable=true`). The 1440p60 source exists but is
geo-blocked -> THIS is what tells us the proxy will help:

```json
[
  {
    "STABLE-VARIANT-ID": "1440p60",
    "IVS_NAME": "1440p60",
    "BANDWIDTH": 4731966,
    "CODECS": "avc1.640033,mp4a.40.2",
    "RESOLUTION": "2560x1440",
    "FILTER_REASONS": [],
    "AUTHORIZATION_REASONS": ["AUTHZ_GEO", "AUTHZ_NOT_LOGGED_IN"],
    "FRAME-RATE": 60,
    "IVS-VARIANT-SOURCE": "source"
  },
  {
    "STABLE-VARIANT-ID": "ertmpaudio1",
    "IVS_NAME": "ertmpaudio1",
    "BANDWIDTH": 160000,
    "CODECS": "mp4a.40.2",
    "RESOLUTION": "",
    "FILTER_REASONS": ["FR_AUDIO_DISALLOWED"],
    "AUTHORIZATION_REASONS": [],
    "FRAME-RATE": 0,
    "IVS-VARIANT-SOURCE": "transcode"
  }
]
```

For contrast, the GERMAN (unlocked) master's `unavailable-media` no longer lists
1440p — only the audio variant remains withheld:

```json
[
  {"STABLE-VARIANT-ID":"ertmpaudio1","IVS_NAME":"ertmpaudio1","BANDWIDTH":160000,"CODECS":"mp4a.40.2","RESOLUTION":"","FILTER_REASONS":["FR_AUDIO_DISALLOWED"],"AUTHORIZATION_REASONS":[],"FRAME-RATE":0,"IVS-VARIANT-SOURCE":"transcode"}
]
```

### D) Master playlist (GERMAN token, unlocked) — full in `docs/ultrahd/master.m3u8`

Header session-data (truncated the two long opaque base64 prefetch hints `C`/`E`):

```m3u8
#EXTM3U
#EXT-X-SESSION-DATA:DATA-ID="com.amazon.ivs.unavailable-media",VALUE="W3siU1RBQkxF...(audio-only, see C above)..."
#EXT-X-SESSION-DATA:DATA-ID="NODE",VALUE="87b24480e17e.j.cloudfront.hls.ttvnw.net"
#EXT-X-SESSION-DATA:DATA-ID="USER-IP",VALUE="109.245.135.140"
#EXT-X-SESSION-DATA:DATA-ID="USER-COUNTRY",VALUE="RS"          <- served to Serbia with a German token
#EXT-X-SESSION-DATA:DATA-ID="BROADCAST-ID",VALUE="321464654044"
#EXT-X-SESSION-DATA:DATA-ID="C",VALUE="aHR0cHM6Ly9iYTg4OWQ...(~1.4KB base64, elided)..."
#EXT-X-SESSION-DATA:DATA-ID="E",VALUE="aHR0cHM6Ly9iYTg4OWQ...(~1.4KB base64, elided)..."
```

Variant list (each `#EXT-X-STREAM-INF` is followed by a `*.playlist.ttvnw.net/v1/playlist/<opaque>.m3u8` URL):

```m3u8
#EXT-X-STREAM-INF:BANDWIDTH=4731966,RESOLUTION=2560x1440,CODECS="avc1.640033,mp4a.40.2",FRAME-RATE=60.000,STABLE-VARIANT-ID="1440p60",IVS-NAME="1440p60",IVS-VARIANT-SOURCE="source"
#EXT-X-STREAM-INF:BANDWIDTH=3422999,RESOLUTION=1280x720,CODECS="avc1.4D401F,mp4a.40.2",FRAME-RATE=60.000,STABLE-VARIANT-ID="720p60",IVS-NAME="720p60",IVS-VARIANT-SOURCE="transcode"
#EXT-X-STREAM-INF:BANDWIDTH=1427999,RESOLUTION=852x480,CODECS="avc1.4D401F,mp4a.40.2",FRAME-RATE=30.000,STABLE-VARIANT-ID="480p30",IVS-NAME="480p",IVS-VARIANT-SOURCE="transcode"
#EXT-X-STREAM-INF:BANDWIDTH=630000,RESOLUTION=640x360,CODECS="avc1.4D401F,mp4a.40.2",FRAME-RATE=30.000,STABLE-VARIANT-ID="360p30",IVS-NAME="360p",IVS-VARIANT-SOURCE="transcode"
#EXT-X-STREAM-INF:BANDWIDTH=230000,RESOLUTION=284x160,CODECS="avc1.4D401F,mp4a.40.2",FRAME-RATE=30.000,STABLE-VARIANT-ID="160p30",IVS-NAME="160p",IVS-VARIANT-SOURCE="transcode"
#EXT-X-STREAM-INF:BANDWIDTH=160000,CODECS="mp4a.40.2",STABLE-VARIANT-ID="audio_only",IVS-NAME="audio_only",IVS-VARIANT-SOURCE="transcode"
```

Resolved 1440p60 variant URL (real, from this capture — token now expired):

```
https://euc13.playlist.ttvnw.net/v1/playlist/CpAGK--mAQFmsXyCJ4wOcmEPEuiAEIG66dz6eDPRY4loKp8_mDavz_Me1BjcA63Xqz92wjUKEHtkoeOCYVkqPb6yY3F9hk7KJNyBgVNlY86rhop0XzJnJIju3lc...(opaque, full in docs/ultrahd/urls.txt).m3u8
```

### E) Media (variant) playlist — full in `docs/ultrahd/variant-1440p60.m3u8`

```m3u8
#EXTM3U
#EXT-X-VERSION:3
#EXT-X-TARGETDURATION:6
#EXT-X-MEDIA-SEQUENCE:8883
#EXT-X-TWITCH-LIVE-SEQUENCE:8883
#EXT-X-TWITCH-ELAPSED-SECS:17766.000
#EXT-X-TWITCH-TOTAL-SECS:17798.000
#EXT-X-DATERANGE:ID="...",CLASS="twitch-stream-source",...,X-TV-TWITCH-STREAM-SOURCE="live"
#EXT-X-PROGRAM-DATE-TIME:2026-12-02T00:40:45.889Z
#EXTINF:2.000,live
https://87b24480e17e.j.cloudfront.hls.ttvnw.net/v1/segment/CvUCyKdU1UjmfHEJOEtHP7wky5ggHkxm...(opaque).ts?dna=CoUBk62RB...(opaque)
#EXT-X-PROGRAM-DATE-TIME:2026-12-02T00:40:47.889Z
#EXTINF:2.000,live
https://87b24480e17e.j.cloudfront.hls.ttvnw.net/v1/segment/CvUCD-vJzOj2pODaOOoufqL_vPZmRdFp...(opaque).ts?dna=CoUBk62RB...(opaque)
...
```

Segments are standard `#EXTINF` + absolute `*.cloudfront.hls.ttvnw.net/v1/segment/<opaque>.ts?dna=<opaque>`
URLs — already downloadable by the existing segment loader.

---

## How to mint a fresh token (for live testing)

POST `https://gql.twitch.tv/gql` with header `Client-Id: kimne78kx3ncx6brgo4mv6wki5h1ko`
(+ `Authorization: OAuth <token>` when logged in), operation
`PlaybackAccessToken_Template`, vars `{isLive:true, login:<ch>, isVod:false, vodID:"", playerType:"site"}`.
Response `streamPlaybackAccessToken.value` (the token JSON) + `.signature` go into the
usher URL as `token=` and `sig=`. Add `include_unavailable=true` to see withheld variants.
