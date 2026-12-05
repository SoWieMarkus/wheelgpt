-- name: GetBlockVoteGrant :one
SELECT * FROM "BlockVoteGrant" WHERE "channelId" = sqlc.arg(channel_id);

-- name: UpsertBlockVoteGrant :exec
INSERT INTO "BlockVoteGrant" ("channelId", "refreshToken", "scopes", "broadcasterType", "createdAt")
VALUES (sqlc.arg(channel_id), sqlc.arg(refresh_token), sqlc.arg(scopes), sqlc.arg(broadcaster_type), sqlc.arg(created_at))
ON CONFLICT ("channelId") DO UPDATE SET
    "refreshToken" = excluded."refreshToken",
    "scopes" = excluded."scopes",
    "broadcasterType" = excluded."broadcasterType",
    "createdAt" = excluded."createdAt";

-- name: SetBlockVoteRefreshToken :exec
UPDATE "BlockVoteGrant" SET "refreshToken" = sqlc.arg(refresh_token) WHERE "channelId" = sqlc.arg(channel_id);

-- name: DeleteBlockVoteGrant :exec
DELETE FROM "BlockVoteGrant" WHERE "channelId" = sqlc.arg(channel_id);

-- name: CreateBlockVoteRound :one
INSERT INTO "BlockVoteRound" ("channelId", "pollId", "options", "votes", "state", "createdAt", "endsAt")
VALUES (sqlc.arg(channel_id), sqlc.arg(poll_id), sqlc.arg(options), sqlc.arg(votes), 'running', sqlc.arg(created_at), sqlc.arg(ends_at))
RETURNING "id";

-- name: LatestBlockVoteRound :one
SELECT * FROM "BlockVoteRound" WHERE "channelId" = sqlc.arg(channel_id) ORDER BY "id" DESC LIMIT 1;

-- name: ListRunningBlockVoteRounds :many
SELECT * FROM "BlockVoteRound" WHERE "state" = 'running' ORDER BY "id";

-- name: SetBlockVoteVotes :exec
UPDATE "BlockVoteRound" SET "votes" = sqlc.arg(votes) WHERE "id" = sqlc.arg(id) AND "state" = 'running';

-- name: EndBlockVoteRound :execrows
UPDATE "BlockVoteRound"
SET "state" = sqlc.arg(state), "votes" = sqlc.arg(votes), "winner" = sqlc.arg(winner), "endedAt" = sqlc.arg(ended_at)
WHERE "id" = sqlc.arg(id) AND "state" = 'running';

-- name: DeleteChannelBlockVoteRounds :exec
DELETE FROM "BlockVoteRound" WHERE "channelId" = sqlc.arg(channel_id);
