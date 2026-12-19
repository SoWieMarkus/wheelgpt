/* eslint-disable */
/* tslint:disable */
// @ts-nocheck
/*
 * ---------------------------------------------------------------
 * ## THIS FILE WAS GENERATED VIA SWAGGER-TYPESCRIPT-API        ##
 * ##                                                           ##
 * ## AUTHOR: acacode                                           ##
 * ## SOURCE: https://github.com/acacode/swagger-typescript-api ##
 * ---------------------------------------------------------------
 */

export interface AdminChannelResponse {
  authorizedAt?: string;
  blockVoteConnected: boolean;
  botEnabled: boolean;
  /**
   * unknown, enabled, needs_authorization or disabled
   * @example "enabled"
   */
  chatSubscription: "unknown" | "enabled" | "needs_authorization" | "disabled";
  createdAt: string;
  /** @example "GranaDyy" */
  displayName: string;
  /** @example "12345678" */
  id: string;
  isLive: boolean;
  /** @example "granadyy" */
  login: string;
  /** @example "https://static-cdn.jtvnw.net/user.png" */
  profileImage: string;
  public: boolean;
}

export interface BlockvoteCurrentResponse {
  poll?: BlockvotePollResponse;
  /**
   * ready | missing_scope | not_affiliate | unavailable
   * @example "ready"
   */
  status: string;
}

export interface BlockvoteGrantResponse {
  /** @example "affiliate" */
  broadcasterType: string;
  connected: boolean;
  /**
   * ready | missing_scope | not_affiliate | unavailable
   * @example "ready"
   */
  status: string;
}

export interface BlockvoteOptionBody {
  /**
   * Block model name in the editor.
   * @maxLength 200
   * @example "RoadTechStraight"
   */
  id: string;
  /**
   * @maxLength 100
   * @example "RoadTechStraight"
   */
  name: string;
}

export interface BlockvoteOptionResponse {
  /** @example "RoadTechStraight" */
  id: string;
  /** @example "RoadTechStraight" */
  name: string;
  /** @example 7 */
  votes: number;
}

export interface BlockvotePollResponse {
  endsAt: string;
  /** @example 3 */
  id: number;
  options: BlockvoteOptionResponse[];
  /**
   * Milliseconds until the poll ends, 0 once it is over. Independent of
   * the clock of the caller.
   * @example 42000
   */
  remainingMs: number;
  /**
   * running | finished | cancelled
   * @example "running"
   */
  state: string;
  /** @example 12 */
  totalVotes: number;
  /**
   * Index of the picked option once finished.
   * @example 1
   */
  winner?: number;
}

export interface BlockvoteStartBody {
  /**
   * @min 15
   * @max 300
   * @example 60
   */
  durationSeconds: number;
  /**
   * @maxItems 5
   * @minItems 2
   */
  options: BlockvoteOptionBody[];
}

export interface BotCommandResponse {
  /**
   * everyone, subscriber, vip, moderator or broadcaster
   * @example "everyone"
   */
  access: "everyone" | "subscriber" | "vip" | "moderator" | "broadcaster";
  /** @example ["g"] */
  aliases: string[];
  /** @example 0 */
  cooldownSeconds: number;
  /** @example "Guess the streamer's next personal best on the current map." */
  description: string;
  /** @example "guess" */
  name: string;
  /** @example "!guess 1:23.456" */
  usage: string;
}

export interface ChannelBotResponse {
  /** The streamer granted channel:bot through the new login. */
  authorized: boolean;
  authorizedAt?: string;
  /**
   * unknown, enabled, needs_authorization, disabled, or off when the
   * server doesn't subscribe to chats (local development)
   * @example "enabled"
   */
  chatSubscription: "unknown" | "enabled" | "needs_authorization" | "disabled" | "off";
  enabled: boolean;
  /** @example ["channel:bot"] */
  scopes: string[];
}

export interface ChannelMeResponse {
  /** The streamer may use the admin dashboard. */
  admin: boolean;
  bot: ChannelBotResponse;
  channel: ChannelSummaryResponse;
  /** The server runs in dev mode: the live status can be faked. */
  devMode: boolean;
  settings: ChannelSettingsResponse;
}

export interface ChannelSettingsBody {
  /**
   * @min 0
   * @max 60
   * @example 2.5
   */
  guessDelaySeconds?: number;
  /**
   * @min 0
   * @max 60
   * @example 5
   */
  guessMinAgeSeconds?: number;
  public?: boolean;
}

export interface ChannelSettingsResponse {
  /**
   * Seconds between the PB and the chat announcement (stream delay).
   * @example 2
   */
  guessDelaySeconds: number;
  /**
   * Guesses younger than this are ignored when a PB comes in.
   * @example 0
   */
  guessMinAgeSeconds: number;
  /**
   * List the channel on the website.
   * @example true
   */
  public: boolean;
}

export interface ChannelStatsResponse {
  /** @example 80 */
  channels: number;
}

export interface ChannelSummaryResponse {
  /** @example "GranaDyy" */
  displayName: string;
  /** @example "12345678" */
  id: string;
  isLive: boolean;
  /** @example "granadyy" */
  login: string;
  /** @example "https://static-cdn.jtvnw.net/user.png" */
  profileImage: string;
}

export interface HttpxFieldError {
  /** @example "title" */
  field: string;
  /** @example "is required" */
  message: string;
}

export interface HttpxListDoc {
  items: any[];
}

export interface HttpxProblem {
  /** @example "name_taken" */
  code: string;
  /** @example "this name is already taken" */
  detail: string;
  errors?: HttpxFieldError[];
  /** @example "/api/v1/items" */
  instance: string;
  /** RequestID correlates the response with server logs. */
  requestId?: string;
  /** @example 409 */
  status: number;
  /** @example "Conflict" */
  title: string;
  /** @example "about:blank" */
  type: string;
}

export interface IngameMapBody {
  /**
   * @maxLength 1000
   * @example "Nadeo"
   */
  author: string;
  /**
   * @min 0
   * @example 47904
   */
  authorTime: number;
  /**
   * @min 0
   * @example 72000
   */
  bronzeTime: number;
  /**
   * @min 0
   * @example 0
   */
  championTime: number;
  /**
   * @min 0
   * @example 51000
   */
  goldTime: number;
  /**
   * @maxLength 1000
   * @example "$o$fffSpring 2026 - 07"
   */
  name: string;
  /**
   * @min 0
   * @example 58000
   */
  silverTime: number;
  /**
   * @maxLength 1000
   * @example "Rq3h3pT5ZyvA0lqk1eYyQ2xYb1c"
   */
  uid: string;
}

export interface IngameMapResponse {
  /** @example "Nadeo" */
  author: string;
  medals: IngameMedals;
  /**
   * Name without Trackmania formatting codes.
   * @example "Spring 2026 - 07"
   */
  name: string;
  /** @example 123456 */
  tmxId?: number;
  tmxUrl?: string;
  trackmaniaIoUrl: string;
  /** @example "Rq3h3pT5ZyvA0lqk1eYyQ2xYb1c" */
  uid: string;
}

export interface IngameMedals {
  /** @example 47904 */
  author: number;
  /** @example 72000 */
  bronze: number;
  /**
   * Only if the Champion Medals plugin knows it.
   * @example 46850
   */
  champion?: number;
  /** @example 51000 */
  gold: number;
  /** @example 58000 */
  silver: number;
}

export interface IngameRoomBody {
  /**
   * @maxLength 1000
   * @example "cotd-practice-1"
   */
  login: string;
  /**
   * @min 0
   * @max 2000
   * @example 64
   */
  maxPlayers: number;
  /**
   * @maxLength 1000
   * @example "Cup of the Day Practice"
   */
  name: string;
  /**
   * @min 0
   * @max 2000
   * @example 42
   */
  numberOfPlayers: number;
}

export interface LeaderboardEntryResponse {
  /** @example "tinytires" */
  displayName: string;
  /** @example 2 */
  perfectGuesses: number;
  /** @example 26 */
  points: number;
  /** @example 1 */
  position: number;
  /** @example "98765" */
  userId: string;
}

export interface LeaderboardPeriodsResponse {
  /**
   * The month that is running now.
   * @example "2026-11"
   */
  current: string;
  /**
   * This month, every month with points (newest first) and all-time.
   * @example ["2026-11","2026-10","all-time"]
   */
  periods: string[];
}

export interface PagingPageDoc {
  items: any[];
  /** @example 25 */
  limit: number;
  /** @example 0 */
  offset: number;
  /** @example 120 */
  total: number;
}

export interface PluginPersonalBestBody {
  /**
   * Race time in milliseconds.
   * @min 0
   * @example 47881
   */
  time: number;
}

export interface PluginPersonalBestResponse {
  announceAt?: string;
  /** Why the result is not announced, if it is not. */
  reason?: string;
  round: PluginRoundResponse;
}

export interface PluginRoundResponse {
  /** @example 42 */
  id: number;
  /** @example "Spring 2026 - 07" */
  mapName?: string;
  /** @example 4 */
  participants: number;
  perfect: boolean;
  /** @example 1 */
  points: number;
  /** @example 47881 */
  resultTime: number;
  winners: PluginWinnerResponse[];
}

export interface PluginStatusResponse {
  /** Whether map, room and PB data is accepted right now (stream is live). */
  accepting: boolean;
  /**
   * Whether block votes can run: ready | missing_scope | not_affiliate | unavailable
   * @example "ready"
   */
  blockVote: string;
  botEnabled: boolean;
  /** @example "12345678" */
  channelId: string;
  /** The request used a token of the old backend. */
  legacyToken: boolean;
  /** @example "granadyy" */
  login: string;
}

export interface PluginTokenCreatedResponse {
  createdAt: string;
  /**
   * Shown only once.
   * @example "wgpt_6Q1q..."
   */
  token: string;
}

export interface PluginTokenInfoResponse {
  createdAt?: string;
  exists: boolean;
  lastUsedAt?: string;
  /** A token of the old backend still works. Creating a new token revokes it. */
  legacyTokenActive: boolean;
}

export interface PluginWinnerResponse {
  /** @example "tinytires" */
  displayName: string;
  /** @example 47850 */
  guessTime: number;
  /** @example "98765" */
  userId: string;
}
