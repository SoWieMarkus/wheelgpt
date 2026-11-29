![WheelGPT Banner](images/header.jpg)

<p align="center">
  <strong>A Twitch bot for Trackmania streams.</strong><br />
  Viewers guess your next personal best, check the current map and room, and climb a monthly leaderboard.
</p>

<p align="center">
  <a href="https://wheelgpt.dev"><strong>wheelgpt.dev</strong></a> ·
  <a href="https://openplanet.dev/plugin/wheelgpt-plugin">Openplanet plugin</a> ·
  <a href="https://wheelgpt.dev/api/docs/">API docs</a> ·
  <a href="./docs/switchover.md">Switchover guide</a>
</p>

<p align="center">
  <a href="https://github.com/apps/in-solidarity"><img src="https://github.com/jpoehnelt/in-solidarity-bot/raw/main/static//badge-flat.png" alt="In solidarity" /></a>
</p>

---

WheelGPT was originally built for GranaDyy – the wheel guy – and now brings interactive Trackmania streams to any Twitch channel. A small [Openplanet](https://openplanet.dev) plugin sends your current map, room and personal bests to the server, so the bot in your chat always knows what you are driving.

![The WheelGPT landing page](images/screenshots/landing.png)

## Contents

- [Getting started](#getting-started)
- [Features](#features)
- [Chat commands](#chat-commands)
- [Plugin settings](#plugin-settings)
- [Questions and feedback](#questions-and-feedback)
- [Development](#development)

## Getting started

1. **Log in** on [wheelgpt.dev](https://wheelgpt.dev) with your Twitch account and connect the bot to your channel.
2. **Create a plugin token** on your dashboard.
3. **Install the [Openplanet plugin](https://openplanet.dev/plugin/wheelgpt-plugin)** and paste the token in `Settings` → `WheelGPT Plugin` → `Info` → `Token`.

That's it. Go live, and your viewers can start guessing.

> [!WARNING]
> The token identifies your channel. Keep it to yourself: anyone who has it can send maps and personal bests to your chat in your name. If it leaks, create a new one on the dashboard.

![The streamer dashboard](images/screenshots/dashboard.png)

From the dashboard you can also tune the guessing game:

- **Announcement delay** – wait before posting a PB, so chat doesn't see it before your stream does. Match it to your stream delay.
- **Last-second guesses** – ignore guesses placed shortly before the PB, so nobody guesses while watching you cross the finish.
- **Public listing** – show your channel on wheelgpt.dev. Your leaderboard stays reachable by link either way.

## Features

### Guess the next personal best

Viewers guess your next PB with `!guess <time>`, for example `!guess 12.345` or `!guess 1:23.456`. Times are written as `h:mm:ss.xxx`; hours and minutes are optional, the milliseconds are not.

Whenever you drive a new personal best, the plugin sends it to the server. WheelGPT checks all open guesses and announces the winner in chat:

| Result | Points |
| --- | --- |
| Perfect guess (exact time) | 5 |
| Closest guess of the round | 1 |

### Leaderboard

Every channel gets a public leaderboard at `https://wheelgpt.dev/c/<channel>`. It starts over every calendar month, and an all-time board keeps every point ever earned. Viewers can search for themselves and browse older months.

![A channel leaderboard with the current map and room](images/screenshots/leaderboard.png)

In chat, `!lb` shows this month's top 5, `!lb all` the all-time top 5 and `!lb <username>` a viewer's position in both. Friendly competition, more YEK.

### Current map

`!map` shows the map you are playing with its medal times and a [trackmania.io](https://trackmania.io) link. If you use the [Champion Medals](https://openplanet.dev/plugin/championmedals) plugin, the Champion medal is included too.

### Current room

`!room` shows the server room you are playing in, with its name and player count.

## Chat commands

![All chat commands](images/screenshots/commands.png)

| Command | Alias | What it does | Who |
| --- | --- | --- | --- |
| `!guess 1:23.456` | `!g` | Guess the streamer's next personal best on the current map | everyone |
| `!myguess` | `!mg` | Show your current guess | everyone |
| `!result 1:23.456` | | End the round by hand with the final time | moderators |
| `!resetguesses` | `!rg` | Delete all open guesses | moderators |
| `!map` | | Show the current map with its medals and links | everyone |
| `!room` | | Show the server room the streamer is playing in | everyone |
| `!lb [all \| name]` | `!wgpt-leaderboard` | Top guessers of this month or of all time, or one viewer's position | everyone |
| `!format @viewer` | | Explain the time format for guesses | everyone |
| `!wgpt-emotes` | | List the 7TV emotes WheelGPT uses | moderators |
| `!wheelgpt` | `!wgpt` | What is this bot? | everyone |

## Plugin settings

Every feature can be switched off in the plugin under `Settings` → `WheelGPT Plugin` → `Info`:

| Setting | Effect when disabled |
| --- | --- |
| Send PBs to WheelGPT | Personal bests are not sent, guesses are never resolved |
| Send Map to WheelGPT | `!map` has nothing to show |
| Send Room to WheelGPT | `!room` has nothing to show |

The server only accepts the plugin's data while you are live on Twitch.

## Questions and feedback

Feel free to reach out if you have questions about the plugin or the bot:

- Discord: `sowiemarkus`
- Mail: [markus.u.wieland@gmail.com](mailto:markus.u.wieland@gmail.com)
- Or open an [issue](https://github.com/SoWieMarkus/wheelgpt/issues)

## Development

The bot is a Go service that talks to Twitch through EventSub and the Helix API. The website is built with React and Vite and served by nginx. The HTTP API is documented with OpenAPI: browse it at [wheelgpt.dev/api/docs](https://wheelgpt.dev/api/docs/) or read [api/openapi/swagger.yaml](./api/openapi/swagger.yaml).

You need Go (see `go.mod`), Node 24 and Docker. `make help` lists everything.

```sh
cp .env.example .env
make up        # website :3000, API docs :3000/api/docs/index.html, Grafana :3001
```

The dev stack runs with `DEV_MODE=true`. Without Twitch credentials you log in at `/api/v1/auth/dev?login=you`, and chat replies are written to the log. The dashboard then has a **Dev mode** section with a "Go live" switch: the plugin's data is only accepted while the stream is live, so this lets you test the plugin (Openplanet setting *Test Local*) without streaming.

For hot reload run the pieces natively:

```sh
make backend   # API on :8080, metrics on :9091
make website   # Vite on :5173, proxies /api to :8080
```

After changing SQL or handler annotations run `make generate` (sqlc, swag, website API types). `make lint` and `make test` run what CI runs.

<details>
<summary><strong>Repository layout</strong></summary>

The layout follows [bookmarks](https://github.com/SoWieMarkus/bookmarks).

| Path | What |
| --- | --- |
| `cmd/wheelgpt/` | Entry point of the backend |
| `internal/app/` | Composition root: config, router, wiring, background jobs |
| `internal/{auth,channel,plugin,ingame,guess,leaderboard,bot,eventsub}/` | Features, each with handler, service and repository |
| `internal/trackmania/` | Race times, medals and the chat texts |
| `internal/platform/` | Shared plumbing: `store` (SQLite, goose migrations, sqlc), `httpx`, `metrics`, `twitch`, `tmx` |
| `api/openapi/` | OpenAPI spec generated by swag from the handler annotations |
| `website/` | React + Vite website, served by nginx |
| `deploy/` | Dockerfiles of the backend and the website |
| `dev/` | Docker Compose stack for local development |
| `monitoring/` | Prometheus, alerts and the Grafana dashboard |
| `openplanet/` | Openplanet plugin |
| `docs/switchover.md` | Moving from the old TypeScript bot |

</details>

## In action

<img src="./images/example.jpg" alt="WheelGPT answering in a Twitch chat" width="100%" />

## License

[MIT](./LICENSE)
