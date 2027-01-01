<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".logo/logo2.png">
  <img alt="LibreSpeed" src=".logo/logo3.png" width="360">
</picture>

# LibreSpeed

![AI-assisted](https://img.shields.io/badge/AI-assisted-orange)

No Flash, No Java, No WebSocket, No Bullshit.

A self-hosted speed test in a single Go binary. The browser measures download, upload, ping and jitter with
XMLHttpRequest and Web Workers, and the binary includes the web UI, so there is nothing else to install.

This is a fork of [librespeed/speedtest-go](https://github.com/librespeed/speedtest-go).
The [upstream notes](docs/upstream.md) list the commits we've reviewed and what we took from them.

![Speed test](docs/screenshots/speedtest.png)

| Stability test | Statistics |
| --- | --- |
| ![Stability test](docs/screenshots/stability.png) | ![Statistics, latest tests](docs/screenshots/stats-list.png) |

<details>
<summary>A single test on the statistics page</summary>

![Statistics, one test](docs/screenshots/stats-detail.png)

</details>

## Features

* Download and upload speed, ping and jitter, with a live speed chart
* A progress bar that changes color as the speed test moves through its phases
* Latency and jitter while downloading and uploading, after each transfer's warm-up
* A speed test summary with separate lines for idle latency, download and upload
* Jitter as the average change between consecutive pings, shown with the smallest and largest change
* IP address, ISP and country of the client
* Connection stability test at `/stability/`, with latency over time, jitter, the p50 and p95 of both, failed
  requests, an alert threshold and CSV export. It runs idle, while downloading, while uploading, or all three in turn.
  It shows latency for each phase and leaves out warm-up pings. Under load, the summary compares p95 and the average
  of the slowest 5% of pings with their idle values. Add `?load=download`, `?load=upload` or `?load=all` to the address
  to choose the load when you open the page.
  [How the stability test works](docs/stability.md) shows its timers, workers and warm-ups in diagrams
* Optional result storage, with a shareable result image, a JSON API and a password-protected statistics page
* Multiple test servers to choose from
* English and Ukrainian, picked from the browser's language or a switch on every page
* Light and dark themes on the speed test, stability test and statistics pages. The browser's preference sets the
  theme until you pick one with the switch. The site remembers your choice.
* The running version next to the source code link on every page, linked to its release page. `/version` returns it
  as JSON
* Layouts for desktop and phone
* Optional IP redaction for stored results
* Supports the [PROXY protocol](https://www.haproxy.org/download/2.3/doc/proxy-protocol.txt)
* Answers the PHP backend's endpoints too, with their `.php` suffixes and `/backend/` prefix

The pages work in current versions of Firefox, Chrome, Edge and Safari, on desktop and mobile.

## Installation

### Prebuilt binaries

Release archives are available for Linux, macOS and Windows on amd64 and arm64.
For other platforms, [build from source](#from-source).

Download the archive for your platform from the [latest release](https://github.com/sprytnyk/speedtest-go/releases/latest).
On macOS, choose `darwin_arm64` for Apple silicon or `darwin_amd64` for Intel.

<details>
<summary>Verify a download</summary>

Save `SHA256SUMS` and `SHA256SUMS.asc` from the same release beside the
archive. With the signing key in your GnuPG keyring, run this command in
that directory using GNU `sha256sum`.

```sh
gpg --verify SHA256SUMS.asc SHA256SUMS && sha256sum --ignore-missing -c SHA256SUMS
```

</details>

1. Unpack the archive and edit [`settings.toml`](#configuration).
2. Run `./speedtest-backend` on Linux or macOS, or `.\speedtest-backend.exe` in Windows PowerShell.

The server reads `settings.toml` from the current directory. Use `-c /path/to/settings.toml`
to choose another file or `-version` to print the version.

The test is then served at `http://<host>:8989/`.

### Docker

Every release publishes images for `linux/amd64`, `linux/arm64`, `linux/arm/v7` and `linux/386` to the GitHub
Container Registry. To download a specific release, replace `vX.Y.Z` with its tag.

```sh
docker pull ghcr.io/sprytnyk/speedtest-go:vX.Y.Z
```

To run the latest release, use the `latest` tag.

```
docker run -d -p 8989:8989 ghcr.io/sprytnyk/speedtest-go:latest
```

> [!NOTE]
> The image contains the repository's `settings.toml`, which keeps results in memory. They're gone when the
> container restarts. To keep them, use SQLite on a volume, as below.

To change settings, mount your own file over `/app/settings.toml`, or use environment variables:

```
docker run -d -p 8989:8989 -e SPEEDTEST_DATABASE_TYPE=sqlite -e SPEEDTEST_DATABASE_FILE=/data/speedtest.db \
  -v speedtest-data:/data ghcr.io/sprytnyk/speedtest-go:latest
```

The image also has a copy of the web UI in `/app/assets`. To offer [several test servers](#multiple-servers), mount
your `server-list.json` there and point `assets_path` at that folder:

```
docker run -d -p 8989:8989 -e SPEEDTEST_ASSETS_PATH=/app/assets \
  -v "$PWD/server-list.json:/app/assets/server-list.json:ro" ghcr.io/sprytnyk/speedtest-go:latest
```

### systemd

[`systemd/`](systemd/) has a hardened unit with socket activation and setup steps.

> [!IMPORTANT]
> * `MemoryDenyWriteExecute=true` works with the release binaries, but not with binaries packed with UPX, which
>   unpack themselves into executable memory.
> * With `DynamicUser=true`, a SQLite or BoltDB file needs a writable place that survives restarts. Add
>   `StateDirectory=speedtest` to the unit and set `database_file="/var/lib/speedtest/speedtest.db"`.

### From source

Building needs Go 1.27 or later:

```
git clone https://github.com/sprytnyk/speedtest-go
cd speedtest-go
go build -ldflags "-w -s -X main.version=$(git describe --tags)" -trimpath -o speedtest-backend .
```

The binary embeds the web UI from `web/assets`, so you only copy `speedtest-backend` and `settings.toml` to the
server.

With Make installed, you can also use these commands from the project root.

| Command | What it does |
| --- | --- |
| `make build` | Builds `./speedtest-backend`. |
| `make run` | Builds and starts the server with `settings.toml`. Use `make run ARGS="-c path/to/settings.toml"` to choose another file. |
| `make clean` | Deletes `./speedtest-backend` and all of `dist/`, including local releases, signatures and notes. |
| `make screens` | Replaces the four PNGs in `docs/screenshots/` using sample data and the latest reachable version tag. Requires Node.js and Chromium. |

`scripts/build-release.sh` writes the six release archives and `SHA256SUMS` to `dist/`. The
*Release builds* workflow runs it for every version tag, and you can start it from the Actions tab for any branch. It
keeps the archives as a downloadable artifact of the run. The builds are reproducible, so the same commit gives the
same checksums on any machine with the same Go toolchain.

## Configuration

The server reads its settings from `settings.toml`. The file in this repository lists every key. An
environment variable named `SPEEDTEST_` plus the key in capitals, such as `SPEEDTEST_LISTEN_PORT=8080`, overrides
the key in the file.

| Key | Meaning |
| --- | --- |
| `bind_address`, `listen_port` | Where to listen. An empty address listens on all interfaces; the port defaults to 8989. |
| `url_base` | Path prefix when the test is served below the site root, such as `/librespeed`. |
| `proxyprotocol_port` | Extra port that expects the PROXY protocol, `0` to disable. |
| `trusted_proxies` | IP addresses or CIDR ranges of [reverse proxies](#behind-a-reverse-proxy) that can report the client's IP. Defaults to `[]`. |
| `trusted_proxy_header` | Which header to read from those proxies. Defaults to `X-Forwarded-For`. |
| `assets_path` | Directory with your own copy of the web UI. When it is empty or missing, the server uses the built-in UI. |
| `ip_lookup_url` | ISP lookup API, see [ISP lookup and privacy](#isp-lookup-and-privacy). |
| `database_type` | Where results are stored: `none`, `memory`, `bolt`, `sqlite`, `mysql`, `postgresql` or `mssql`. |
| `database_file` | Database file for `bolt` and `sqlite`. |
| `database_hostname`, `database_port`, `database_name`, `database_username`, `database_password` | Connection settings for MySQL, PostgreSQL and MSSQL. Only MSSQL uses `database_port`. |
| `statistics_password` | Password of the statistics page. The page stays locked while it is `PASSWORD` or empty. |
| `redact_ip_addresses` | Store results without the client's IP address and hostname. |
| `enable_tls`, `tls_cert_file`, `tls_key_file` | Serve HTTPS directly. The server always uses HTTP/1.1. |

### Behind a reverse proxy

> [!IMPORTANT]
> When upgrading, add your reverse proxy to `trusted_proxies`. With the default empty list, the server ignores
> forwarding headers and uses the proxy's IP for ISP lookups and stored results.

If the proxy connects over IPv4 loopback and sets `X-Real-IP` to the client's address, use these settings.

```toml
trusted_proxies = ["127.0.0.1"]
trusted_proxy_header = "X-Real-IP"
```

For `X-Forwarded-For`, list each proxy you control in `trusted_proxies`. Each proxy must append the IP of the
client or proxy that connected to it. The server reads the chain from right to left and uses the first address
outside the trusted list.

For `X-Real-IP`, `Client-IP` or `CF-Connecting-IPv6`, the proxy must overwrite the selected header on every
request. The server reads only that header. If it is missing or invalid, the server uses the connection address.

In Docker, separate multiple addresses or ranges with commas in `SPEEDTEST_TRUSTED_PROXIES`. Set
`SPEEDTEST_TRUSTED_PROXY_HEADER` to select the header.

### Multiple servers

To let users choose between test servers, put a `server-list.json` into your `assets_path` directory:

```json
[
  {
    "name": "Kyiv, UA",
    "server": "https://kyiv.example.com/",
    "dlURL": "garbage",
    "ulURL": "empty",
    "pingURL": "empty",
    "getIpURL": "getIP",
    "sponsorName": "Example ISP",
    "sponsorURL": "https://example.com/"
  }
]
```

The page pings every server and selects the closest. Without the file, the test runs against the server that
serves the page. The `empty`, `garbage` and `getIP` endpoints send `Timing-Allow-Origin: *` so the browser can
read detailed timings even when the page and the test server are on different origins.

## Getting accurate results

The numbers in this section come from a 100 Mbps wired line about 45 ms from the server, tested in Brave and
Chromium. The article [Self-hosted speed tests need HTTP/1.1 and
BBR](https://sprytnyk.dev/posts/self-hosted-speed-tests-http1-bbr/) has the full measurements.

### Serve the test over HTTP/1.1

Over HTTP/2, the browser sends every download stream through one TCP connection. On that line one connection reached
30 to 45 Mbps, so the page showed 36 to 42 Mbps. Six HTTP/1.1 connections reached 94 Mbps. The latency under
load was wrong as well. The page's pings shared the connection and waited behind download data, so they showed 220
to 350 ms instead of 44 ms.

Over HTTP/1.1 the page downloads with 4 connections and leaves one of the browser's 6 per server for the pings. The
server only speaks HTTP/1.1, so this matters behind a reverse proxy. In Caddy, set the protocols in the global
options:

```
{
	servers {
		protocols h1
	}
}
```

> [!WARNING]
> Caddy uses this setting for every site on the same port.

HTTP/3 doesn't use one TCP connection either, but the results depended on the browser. Firefox downloaded at 91 to
105 Mbps, but its pings under load showed 1,050 to 1,300 ms. Brave reached 87 to 95 Mbps when forced onto HTTP/3,
and 47 to 51 Mbps when it chose HTTP/3 itself.

### Use BBR on the server

Linux uses cubic congestion control by default. When a cubic connection loses packets, it slows down, and at 45 ms
it takes seconds to speed up again. `time_auto` ends a fast download after 6 to 9 seconds and a fast upload after
about 12, so the download ended before the connections caught up. With BBR, the page's average rose from 62 to 84
Mbps. One connection reached 57 to 90 Mbps, up from 30 to 36 Mbps with cubic. To switch, run as root:

```
echo tcp_bbr > /etc/modules-load.d/bbr.conf
echo 'net.ipv4.tcp_congestion_control = bbr' > /etc/sysctl.d/60-bbr.conf
modprobe tcp_bbr
sysctl -p /etc/sysctl.d/60-bbr.conf
```

The change applies to new connections.

> [!NOTE]
> With BBR the latency under load rose from about 60 ms to between 120 and 150 ms, because the test now fills the
> line and the line's queue fills with it.

### Raise the TCP buffers for fast, distant users

A connection can only send as much data as its buffer holds before the other side confirms it arrived. Its top
speed is about the buffer size divided by the ping. By default Linux lets each connection use up to 4 MB for
sending and 6 MB for receiving, and keeps part of that for itself. 100 Mbps at 45 ms needs about 0.6 MB, but 1 Gbps
at 100 ms needs about 12.5 MB. On [#872](https://github.com/librespeed/speedtest/issues/872#issuecomment-6362608909),
a user fixed slow results on a very fast connection by raising the buffers along with BBR. The test uses several
connections, so 16 MB each is enough for 1 Gbps at well over 100 ms. To raise them, run as root:

```
cat > /etc/sysctl.d/60-tcp-buffers.conf <<'EOF'
net.ipv4.tcp_rmem = 4096 131072 16777216
net.ipv4.tcp_wmem = 4096 16384 16777216
EOF
sysctl -p /etc/sysctl.d/60-tcp-buffers.conf
```

The `net.ipv4` settings cover IPv6 too.

### Keep the grace times

The worker ignores the first 1.5 seconds of the download and 3 seconds of the upload, while connections speed up.
With `time_dlGraceTime` and `time_ulGraceTime` set to `0` in `settings.json`, the test counts that start. The page's
average was 49 Mbps with both at `0`, and 62 Mbps with the defaults.

## Storing results

The server stores a result when the page sends it at the end of a test. That gives every test an ID, the **Share**
button with a result image, and the statistics page. Images opened from the **Share** button or the statistics page
use the current theme. To turn on result storage:

1. Choose a database with `database_type`. `sqlite` is the simplest. It only needs `database_file` and creates its
   tables itself.
2. Set `statistics_password` to open the statistics page at `/stats/`. The page stays locked while it is `PASSWORD`,
   the default.
3. Copy `web/assets` to a directory of your own, set `assets_path` to it, and add a `settings.json` there:

    ```json
    { "telemetry_level": "full" }
    ```

    `basic` stores the results only. `full` also stores the test log, which the statistics page shows.

> [!IMPORTANT]
> Put your contact address into the privacy policy in `index.html` in place of `krlsv@pm.me`. A note above the
> start button links to the policy, and visitors send deletion requests to that address.

The server accepts telemetry requests up to 1 MiB. It rejects larger requests before saving a result.

Open stored tests at these URLs.

* `/results/?id=<id>` opens the PNG. Add `&lang=uk` for Ukrainian or `&theme=light` for the light theme.
* `/results/json?id=<id>` returns the result as JSON.
* `/stats/` lists 100 stored tests per page, newest first. Find a test by ID or IP address. Filter by date or set a
  minimum for download speed, upload speed, idle latency, or jitter. Delete one test, selected tests, or all tests.

### Databases

* **Memory** keeps the latest 100 tests until the server restarts.
* **SQLite** and **BoltDB** need nothing but the file, and SQLite runs in WAL mode.
* For **PostgreSQL**, **MySQL** and **MSSQL**, create the database and import the schema from
  `database/{postgresql,mysql,mssql}`, for example `psql speedtest < database/postgresql/telemetry_postgresql.sql`.
* **MySQL** takes the Go driver's address format in `database_hostname`, not a bare hostname:

    ```toml
    database_hostname="tcp(db.example.com:3306)"        # TCP, port is required
    database_hostname="unix(/run/mysqld/mysqld.sock)"   # Unix socket
    database_hostname=""                                # TCP to 127.0.0.1:3306
    ```

    A bare value such as `localhost` fails at startup with `default addr for network 'localhost' unknown`.

* The server looks up results by `uuid`, so the schemas index that column. SQLite adds the index on startup. In a
  PostgreSQL, MySQL or MSSQL database made from an older schema, add it by hand:

    ```sql
    -- PostgreSQL
    CREATE INDEX speedtest_users_uuid_idx ON speedtest_users (uuid);
    -- MySQL
    CREATE INDEX speedtest_users_uuid_idx ON speedtest_users (uuid(26));
    -- MSSQL (nvarchar(max) columns cannot be indexed)
    ALTER TABLE speedtest_users ALTER COLUMN uuid nvarchar(64) NULL;
    CREATE NONCLUSTERED INDEX IX_speedtest_users_uuid ON speedtest_users (uuid);
    ```

## ISP lookup and privacy

> [!IMPORTANT]
> The `settings.toml` in this repository, and so the Docker image, sends each client's IP address to
> [ip.sprytnyk.dev](https://ip.sprytnyk.dev/openapi.json) to look up their ISP and country. To turn that off, set
> `ip_lookup_url=""`.

The client's ISP and country come from the API set in `ip_lookup_url`. Without the key, there are no lookups. The
server sends only the client's IP address, with no API key, cookies or other identifiers. It never sends private or
special addresses, such as CGNAT and IPv6 ULA ranges. It takes the client IP from the connection unless you
configure a [trusted reverse proxy](#behind-a-reverse-proxy).

* To use another API, point `ip_lookup_url` at it. The server replaces `{ip}` in the URL with the client's IP, and
  the response must be JSON with `ip`, `city`, `country`, `iso_code` and `org` fields.
* To turn lookups off for everyone, set `ip_lookup_url=""` or leave the key out. To turn them off in the web UI
  only, set `getIp_ispInfo: false` in its settings.

## Differences from the PHP backend

* Test IDs are random [ULIDs](https://github.com/ulid/spec) instead of auto-increment numbers, so nobody can guess
  them. `enable_id_obfuscation` isn't needed and isn't supported.
* The server looks up the ISP with the API described above instead of ipinfo.io or an offline GeoIP database, so it
  needs no API key or `.mmdb` file.
* The server doesn't calculate the distance between client and server, so it ignores `server_lat`, `server_lng`,
  `ipinfo_api_key` and `geoip_database_file`.

## License

Copyright (C) 2016-2020 Federico Dossena  
Copyright (C) 2020 Maddie Zhan  
Copyright (C) 2026 Vladyslav Krylasov  

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Lesser General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU Lesser General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/lgpl>.
