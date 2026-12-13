# APP-PROXY-GO

A go-based backend service that connects to `Github`, `Steam` and `Spotify` to return data to my frontend, [nsfw.arhm.dev](https://nsfw.arhm.dev)

### Preface

so instead of it being a 1-to-1 rewrite, I have tried my best to learn best practices and implement it here.

- **Services as clients**: What we've done here is abstract each service as a client. Each "client" has a cfg associated with it, which holds env vars and stuff. We define various methods (that are essentially API calls to these services) as methods of the struct `Client`. hence all methods can share the cfg. So,
**package -> client -> method[1..n]**. This pattern is very similar to java.

- **The "Server" Struct Pattern**: We avoid global state by encapsulating all our application's dependencies (clients) into a single Server struct. Our HTTP handlers are methods on this struct, giving them clean, controlled access to these dependencies.

### THIS IS MOSTLY A RE-WRITE OF MY APP IN EXPRESS, FOR EDUCATIONAL PURPOSES.

### Log

- [29/8/25]: Finished porting steam API integration
- [14/10/25]: I forgot to keep this updated
- [13/12/26]: *sighs* wow

## APIs

### General Structure

GET `/{service}/{data}`

### Current Services:
- Github
- Steam
- Spotify
- Misc

## Run and debug in VS Code

Install the Go extension and its Delve debugger. Create a root `.env` from
`.env.example`, fill in the required values, and add `HMAC_SECRET`. Ensure Redis
is available at `REDIS_ADDR`. Then select **Debug app proxy** in Run and Debug
and press F5. The server listens on port 8080.

## Spotify refresh token

The refresh token tool exchanges a Spotify authorization code for an access token and refresh token.

1. Add `SPOTIFY_CLIENT_ID`, `SPOTIFY_CLIENT_SECRET`, and `SPOTIFY_REDIRECT_URI` to a root `.env` file.
2. Open this URL in a browser, replacing `YOUR_CLIENT_ID` and `YOUR_REDIRECT_URI`:

```text
https://accounts.spotify.com/authorize?client_id=YOUR_CLIENT_ID&response_type=code&redirect_uri=YOUR_REDIRECT_URI&scope=user-read-currently-playing%20user-top-read
```

The redirect URI must be URL-encoded and must already be registered as a redirect URI for the Spotify application.

3. After authorizing, Spotify redirects to the configured URI with a `code` query parameter:

```text
YOUR_REDIRECT_URI?code=AUTHORIZATION_CODE
```

4. Replace the `authCode := "code"` placeholder in `cmd/tools/ref/main.go` with the authorization code from the redirect URL.
5. Run the tool:

```sh
go run ./cmd/tools/ref
```

Copy the printed refresh token into `SPOTIFY_REFRESH_TOKEN` in the deployment environment or local `.env` file. This tool is for local setup only.