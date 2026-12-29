# Upstream changes

This page tracks which changes we took from [librespeed/speedtest-go](https://github.com/librespeed/speedtest-go).

## Reviewed through `7d69953` (v1.1.7)

| Upstream commit | What we did |
| --- | --- |
| [`c1016b4` · Stability page fixes](https://github.com/librespeed/speedtest-go/commit/c1016b442311f0b2db459e97524dfcadcee5c7eb) | Skipped. The fork already updates chart colors on theme changes and has its own button styles. |
| [`d6ace63` · Cross-origin timing](https://github.com/librespeed/speedtest-go/commit/d6ace636ca5df17e949143ad6c994f20c3e2d793) | Added `Timing-Allow-Origin: *` to `empty`, `garbage` and `getIP` so browsers can read detailed timings across origins. |
| [`b17db35` · Update chi](https://github.com/librespeed/speedtest-go/commit/b17db3586ba71dd12c69bc171f4b89c015a70c68) | Already on v5.5.0. |
| [`7ff99bd` · Trusted proxies](https://github.com/librespeed/speedtest-go/commit/7ff99bd134a6ae572e9db78efa50bde66ab1ed44) | Added [trusted proxies](../README.md#behind-a-reverse-proxy) for ISP lookups and stored results. We parse the list once at startup and read only the configured header. By default we ignore all forwarding headers. |
| [`a0c2320` · Docker README cleanup](https://github.com/librespeed/speedtest-go/commit/a0c2320a1edeaf6c37f28126bde38a93d4998f18) | Skipped. The note only concerned upstream's Docker image. |
| [`7d69953` · Compose image tag](https://github.com/librespeed/speedtest-go/commit/7d69953f8713ac103f7cd9eea4a67a905b3c3bd6) | Kept `latest`. The fork publishes it for each release. |

## Earlier review through `56ca7c4`

These are the seven upstream commits after the shared base, `59cff12`.

| Upstream commit | What we did |
| --- | --- |
| [`367cd2e` · Results view and telemetry](https://github.com/librespeed/speedtest-go/commit/367cd2e9cff67074902d04e8b80f2008040537a9) | Limited telemetry requests to 1 MiB, stopped logging expected client disconnects on writes, and added stats pagination and filters. |
| [`9ee94bb` · Run without a server list](https://github.com/librespeed/speedtest-go/commit/9ee94bb361610fbb1e5b79496d2e74b48ab9be04) | Already covered. Without a server list, the fork tests against the server that serves the page. Telemetry stays off unless you turn it on. |
| [`2411619` · Exclude failed uploads](https://github.com/librespeed/speedtest-go/commit/24116199bbca2ccd661bb61d187f042f0d8ccf49) | Changed the worker so that uploads the server rejects, including HTTP errors, don't count toward the speed. Pings and upload bytes still start counting when the same warm-up ends. |
| [`f6dc876` · MySQL connection format](https://github.com/librespeed/speedtest-go/commit/f6dc876f1896e92f481616e6338200ffee0626a6) | Already documented in the README and settings. |
| [`84e771d` · Manual GitHub releases](https://github.com/librespeed/speedtest-go/commit/84e771dc7775d55428ba6859b56bd2af69cc2642) | Skipped. The fork already builds release archives from tags and on demand. |
| [`654df71` · Stability page](https://github.com/librespeed/speedtest-go/commit/654df712c6f7ad6902cb2fe86df9c287b7409fdc) | Took the fix that stops the test only once. Unlike upstream, the page still reads the worker's last update, so the last pings reach the results. The upstream worker matches the fork's October 10 version. |
| [`56ca7c4` · Docker assets and server list](https://github.com/librespeed/speedtest-go/commit/56ca7c49d428363640ed9a7e015e087f50f6ecb9) | Took the web UI copy in the image and documented how to mount a server list. Skipped the example list of third-party servers and the README changes. |

