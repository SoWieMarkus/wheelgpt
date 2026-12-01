-- +goose Up
-- Block vote: viewers pick the next editor block in a native Twitch poll.

-- The streamer's grant to create polls. Only stored after the streamer opted
-- in on the dashboard. The refresh token is encrypted (AES-GCM).
CREATE TABLE IF NOT EXISTS "BlockVoteGrant" (
    "channelId" TEXT NOT NULL PRIMARY KEY,
    "refreshToken" TEXT NOT NULL,
    "scopes" TEXT NOT NULL,
    -- partner | affiliate | '' (polls need affiliate or partner)
    "broadcasterType" TEXT NOT NULL DEFAULT '',
    "createdAt" INTEGER NOT NULL
);

-- One row per vote. "options" and "votes" are JSON arrays in choice order.
CREATE TABLE IF NOT EXISTS "BlockVoteRound" (
    "id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    "channelId" TEXT NOT NULL,
    "pollId" TEXT NOT NULL,
    "options" TEXT NOT NULL,
    "votes" TEXT NOT NULL DEFAULT '[]',
    -- running | finished | cancelled
    "state" TEXT NOT NULL,
    -- index into options, set when finished
    "winner" INTEGER,
    "createdAt" INTEGER NOT NULL,
    "endsAt" INTEGER NOT NULL,
    "endedAt" INTEGER
);
CREATE INDEX IF NOT EXISTS "BlockVoteRound_channel_idx" ON "BlockVoteRound"("channelId", "id");
CREATE INDEX IF NOT EXISTS "BlockVoteRound_state_idx" ON "BlockVoteRound"("state");

