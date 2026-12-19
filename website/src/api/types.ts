// Friendly names for the generated API schema. Run `make generate` after
// changing the Go handlers to refresh schema.gen.ts.
import type * as Schemas from "./schema.gen";

export type Problem = Schemas.HttpxProblem;
export type Channel = Schemas.ChannelSummaryResponse;
export type Me = Schemas.ChannelMeResponse;
export type Settings = Schemas.ChannelSettingsResponse;
export type SettingsBody = Schemas.ChannelSettingsBody;
export type BotConnection = Schemas.ChannelBotResponse;
export type Stats = Schemas.ChannelStatsResponse;
export type Command = Schemas.BotCommandResponse;
export type GameMap = Schemas.IngameMapResponse;
export type Medals = Schemas.IngameMedals;
export type Room = Schemas.IngameRoomBody;
export type Periods = Schemas.LeaderboardPeriodsResponse;
export type Entry = Schemas.LeaderboardEntryResponse;
export type TokenInfo = Schemas.PluginTokenInfoResponse;
export type TokenCreated = Schemas.PluginTokenCreatedResponse;
export type BlockVoteGrant = Schemas.BlockvoteGrantResponse;
export type AdminChannel = Schemas.AdminChannelResponse;

export interface List<T> {
  items: T[];
}

export interface Page<T> {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}
