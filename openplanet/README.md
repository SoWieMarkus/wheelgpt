# WheelGPT Plugin

The Openplanet plugin of [WheelGPT](https://wheelgpt.dev), a Twitch bot for Trackmania streams. It sends your current map, room and personal bests to WheelGPT, so viewers can use `!map`, `!room` and guess your next PB with `!guess`. In the map editor, **Block Vote** lets your chat pick the next block in a Twitch poll (off by default).

## Setup

1. Log in on [wheelgpt.dev](https://wheelgpt.dev) with Twitch and create a plugin token on your dashboard.
2. Paste it in `Settings` → `WheelGPT Plugin` → `Info` → `Token`. Keep the token secret: anyone with it can send data in your name.

Features, chat commands and all settings are described in the [WheelGPT README](https://github.com/SoWieMarkus/wheelgpt#readme).

## Building

From the repository root, `make plugin` packs `info.toml` and `src/` into `openplanet/build/wheelgpt.op`.

## Questions and feedback

- Discord: sowiemarkus
- Twitter: https://twitter.com/sowiemarkus
