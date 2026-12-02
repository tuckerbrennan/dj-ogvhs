# Plex upload

Run the uploader on the Plex host. It streams each upload to the configured
library directory. On completion it publishes the original filename atomically
and returns a conflict if that filename already exists. The default per-file
limit is 10 GB (10,000,000,000 bytes).

1. From this directory, build with `go build -o plex-upload main.go` and install
   the binary at `/usr/local/bin/plex-upload`.
2. Create the system user `plex-upload`. Set `PLEX_MEDIA_DIR` in
   `/etc/plex-upload.conf` to a directory included in the intended Plex library.
   Give the service user write access. Set up group inheritance on that
   directory so the Plex service can read new files, which use mode 0640.
   The filesystem must support hard links. Enable automatic library scanning
   in Plex if uploads should appear without a manual scan.
3. Install `plex-upload.service` under `/etc/systemd/system/`, reload systemd,
   and enable and start the service. Keep port 9080 on loopback.
4. Point the DNS record for `upload.ogvhs.com` at the Plex host. Add the
   example virtual host to the host's Caddy configuration. Populate
   `/etc/caddy/plex-upload-users` with one username and password hash per line.
   Use `caddy hash-password` and enter the password interactively. Restrict
   access to that file to the administrator and Caddy. Validate and reload
   Caddy, then verify that HTTPS challenges unauthenticated visitors and that
   an authorized test file appears in the intended library.
5. Publish the main site's Upload tab when the upload hostname is ready.

To revoke a login, remove its entry and reload Caddy. To change the per-file
limit, set `UPLOAD_LIMIT_BYTES` in `/etc/plex-upload.conf` and restart the
service.
