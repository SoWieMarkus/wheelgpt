-- +goose Up
-- Block vote: one row per vote, named after the Twitch poll it runs as.
-- "twitchPollId" is the id Twitch gave that poll.
ALTER TABLE "BlockVoteRound" RENAME TO "BlockVotePoll";
ALTER TABLE "BlockVotePoll" RENAME COLUMN "pollId" TO "twitchPollId";
DROP INDEX IF EXISTS "BlockVoteRound_channel_idx";
DROP INDEX IF EXISTS "BlockVoteRound_state_idx";
CREATE INDEX IF NOT EXISTS "BlockVotePoll_channel_idx" ON "BlockVotePoll"("channelId", "id");
CREATE INDEX IF NOT EXISTS "BlockVotePoll_state_idx" ON "BlockVotePoll"("state");
