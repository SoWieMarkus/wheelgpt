import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate } from "react-router";
import { ApiError, blockVoteConnectUrl, loginUrl } from "../api/client";
import {
  useBlockVote,
  useBotConnection,
  useCreatePluginToken,
  useDeleteChannel,
  useDisconnectBlockVote,
  useLiveSwitch,
  useLogout,
  useMe,
  usePluginToken,
  useUpdateSettings,
} from "../api/hooks";
import type { BotConnection, Channel, Me, Settings } from "../api/types";
import { DeleteChannelDialog } from "../components/DeleteChannelDialog";
import {
  Avatar,
  CopyField,
  ErrorNotice,
  Help,
  LiveBadge,
  Notice,
  Skeleton,
} from "../components/ui";
import { useI18n } from "../i18n";
import { formatDate } from "../lib/format";

export function Dashboard() {
  const me = useMe();

  if (me.isPending) return <DashboardSkeleton />;
  if (me.error) {
    return (
      <div className="wrap section">
        <ErrorNotice error={me.error} retry={() => void me.refetch()} />
      </div>
    );
  }
  if (!me.data) return <LoggedOut />;

  return <Sections me={me.data} />;
}

function DashboardSkeleton() {
  return (
    <div className="wrap dashboard">
      <Skeleton head rows={10} />
    </div>
  );
}

function Sections({ me }: { me: Me }) {
  const { channel, bot, settings, devMode, admin } = me;
  const token = usePluginToken();
  const blockVote = useBlockVote();
  const { t } = useI18n();

  if (token.isPending || blockVote.isPending) return <DashboardSkeleton />;

  return (
    <div className="wrap dashboard">
      <header className="dash-head">
        <Avatar src={channel.profileImage} name={channel.displayName} size={64} />
        <div>
          <h1>{channel.displayName}</h1>
          <p className="links">
            <LiveBadge live={channel.isLive} />
            <Link to={`/c/${channel.login}`}>{t.dashboard.publicBoard}</Link>
            {admin && <Link to="/admin">{t.admin.title}</Link>}
          </p>
        </div>
        <LogoutButton />
      </header>

      {devMode && <DevMode channel={channel} />}
      <BotSection bot={bot} />
      <TokenSection />
      <BlockVoteSection />
      <SettingsSection settings={settings} />
      <RemoveSection login={channel.login} />
    </div>
  );
}

function LoggedOut() {
  const { t } = useI18n();
  return (
    <div className="wrap section narrow">
      <h1>{t.dashboard.loggedOutTitle}</h1>
      <p className="lede">{t.dashboard.loggedOutLede}</p>
      <a href={loginUrl("/dashboard")} className="button button--twitch">
        {t.layout.login}
      </a>
    </div>
  );
}

function LogoutButton() {
  const logout = useLogout();
  const navigate = useNavigate();
  const { t } = useI18n();
  return (
    <button
      type="button"
      className="button button--secondary button--small dash-head__logout"
      disabled={logout.isPending}
      onClick={() => logout.mutate(undefined, { onSettled: () => void navigate("/") })}
    >
      {t.dashboard.logout}
    </button>
  );
}

/** One row of the dashboard: what it is on the left, the controls on the right. */
function Section({
  id,
  title,
  intro,
  children,
}: {
  id?: string;
  title: string;
  intro?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section id={id} className="dash-section" aria-label={title}>
      <div className="dash-section__about">
        <h2>{title}</h2>
        {intro && <p>{intro}</p>}
      </div>
      <div className="dash-section__body">{children}</div>
    </section>
  );
}

function DevMode({ channel }: { channel: Channel }) {
  const live = useLiveSwitch();
  const { t } = useI18n();
  return (
    <Section title={t.dashboard.devTitle} intro={t.dashboard.devIntro}>
      {live.error && <ErrorNotice error={live.error} />}
      <button
        type="button"
        className="button button--secondary"
        disabled={live.isPending}
        onClick={() => live.mutate(!channel.isLive)}
      >
        {channel.isLive ? t.dashboard.endStream : t.dashboard.goLive}
      </button>
    </Section>
  );
}

function relogin(text: string) {
  return <a href={loginUrl("/dashboard")}>{text}</a>;
}

function BotSection({ bot }: { bot: BotConnection }) {
  const toggle = useBotConnection();
  const status = bot.enabled ? bot.chatSubscription : "disabled";
  const { t } = useI18n();

  return (
    <Section title={t.dashboard.botTitle}>
      <p className="status-line">
        <span className={`dot dot--${status}`} aria-hidden="true" />
        {t.dashboard.chatStatus[status] ?? status}
      </p>
      {status === "off" && (
        <p className="muted small">{t.dashboard.eventsubOff(<code>EVENTSUB_SYNC</code>)}</p>
      )}
      {status === "unknown" && <p className="muted small">{t.dashboard.tryAgainLater}</p>}
      {bot.enabled && bot.chatSubscription === "needs_authorization" && (
        <Notice tone="warn">{t.dashboard.needsAuth(<code>/mod wheelgpt</code>, relogin)}</Notice>
      )}
      {!bot.authorized && bot.chatSubscription !== "needs_authorization" && (
        <p className="muted small">{t.dashboard.legacyAuth(relogin)}</p>
      )}
      {toggle.error && <ErrorNotice error={toggle.error} />}
      <button
        type="button"
        className={`button${bot.enabled ? " button--secondary" : ""}`}
        disabled={toggle.isPending}
        onClick={() => toggle.mutate(!bot.enabled)}
      >
        {toggle.isPending
          ? t.dashboard.working
          : bot.enabled
            ? t.dashboard.disconnect
            : t.dashboard.connect}
      </button>
    </Section>
  );
}

function TokenSection() {
  const info = usePluginToken();
  const create = useCreatePluginToken();
  const exists = info.data?.exists ?? false;
  const legacy = info.data?.legacyTokenActive ?? false;
  const { t, lang } = useI18n();

  return (
    <Section
      title={t.dashboard.tokenTitle}
      intro={t.dashboard.tokenIntro(<em>{t.dashboard.tokenPath}</em>)}
    >
      {create.data ? (
        <>
          <CopyField label={t.dashboard.newToken} value={create.data.token} secret />
          <p className="muted small">{t.dashboard.copyNow}</p>
        </>
      ) : exists ? (
        <p className="muted small">
          {info.data?.lastUsedAt
            ? t.dashboard.tokenLastUsed(formatDate(info.data.lastUsedAt, lang))
            : t.dashboard.tokenUnused}
        </p>
      ) : legacy ? (
        <p className="muted small">{t.dashboard.legacyToken}</p>
      ) : null}
      {info.error && <ErrorNotice error={info.error} retry={() => void info.refetch()} />}
      {create.error && <ErrorNotice error={create.error} />}
      <button
        type="button"
        className="button button--secondary"
        disabled={create.isPending}
        onClick={() => {
          if (exists && !confirm(t.dashboard.confirmNewToken)) return;
          create.mutate();
        }}
      >
        {exists || legacy ? t.dashboard.createNewToken : t.dashboard.createToken}
      </button>
    </Section>
  );
}

const blockVoteDot: Record<string, string> = {
  ready: "enabled",
  missing_scope: "needs_authorization",
  not_affiliate: "off",
};

function BlockVoteSection() {
  const grant = useBlockVote();
  const disconnect = useDisconnectBlockVote();
  const { t } = useI18n();
  const status = grant.data?.status ?? "";

  // This server has no block votes, so there is nothing to set up.
  if (status === "unavailable") return null;

  return (
    <Section id="block-vote" title={t.dashboard.blockVoteTitle} intro={t.dashboard.blockVoteIntro}>
      {grant.error ? (
        <ErrorNotice error={grant.error} retry={() => void grant.refetch()} />
      ) : (
        <>
          <p className="status-line">
            <span className={`dot dot--${blockVoteDot[status] ?? "disabled"}`} aria-hidden="true" />
            {t.dashboard.blockVoteStatus[status] ?? status}
          </p>
          {t.dashboard.blockVoteHelp[status] && (
            <p className="muted small">{t.dashboard.blockVoteHelp[status]}</p>
          )}
          {disconnect.error && <ErrorNotice error={disconnect.error} />}
          <div className="row">
            {(status === "missing_scope" || status === "not_affiliate") && (
              <a href={blockVoteConnectUrl} className="button button--secondary">
                {status === "missing_scope"
                  ? t.dashboard.blockVoteConnect
                  : t.dashboard.blockVoteReconnect}
              </a>
            )}
            {grant.data?.connected && (
              <button
                type="button"
                className="button button--secondary"
                disabled={disconnect.isPending}
                onClick={() => disconnect.mutate()}
              >
                {t.dashboard.blockVoteDisconnect}
              </button>
            )}
          </div>
        </>
      )}
    </Section>
  );
}

function SettingsSection({ settings }: { settings: Settings }) {
  const [draft, setDraft] = useState(settings);
  const update = useUpdateSettings();
  const dirty = JSON.stringify(draft) !== JSON.stringify(settings);
  const error = update.error instanceof ApiError ? update.error : undefined;
  const fields = error?.fieldErrors ?? {};
  const { t } = useI18n();

  const submit = (e: FormEvent) => {
    e.preventDefault();
    update.mutate(draft, { onSuccess: (next) => setDraft(next) });
  };

  return (
    <Section title={t.dashboard.settingsTitle}>
      <form className="form" onSubmit={submit}>
        <div className="field">
          <div className="field__label">
            <label htmlFor="delay">{t.dashboard.delay}</label>
            <Help id="delay-help">{t.dashboard.delayHelp}</Help>
          </div>
          <div className="field__input">
            <input
              id="delay"
              type="number"
              min={0}
              max={60}
              step={0.5}
              value={draft.guessDelaySeconds}
              onChange={(e) =>
                setDraft({ ...draft, guessDelaySeconds: e.currentTarget.valueAsNumber || 0 })
              }
              aria-describedby="delay-help"
            />
            <span>{t.dashboard.seconds}</span>
          </div>
          {fields.guessDelaySeconds && <p className="field__error">{fields.guessDelaySeconds}</p>}
        </div>

        <div className="field">
          <div className="field__label">
            <label htmlFor="minage">{t.dashboard.minAge}</label>
            <Help id="minage-help">{t.dashboard.minAgeHelp}</Help>
          </div>
          <div className="field__input">
            <input
              id="minage"
              type="number"
              min={0}
              max={60}
              step={1}
              value={draft.guessMinAgeSeconds}
              onChange={(e) =>
                setDraft({ ...draft, guessMinAgeSeconds: e.currentTarget.valueAsNumber || 0 })
              }
              aria-describedby="minage-help"
            />
            <span>{t.dashboard.seconds}</span>
          </div>
          {fields.guessMinAgeSeconds && <p className="field__error">{fields.guessMinAgeSeconds}</p>}
        </div>

        <div className="field__label">
          <label className="check">
            <input
              type="checkbox"
              checked={draft.public}
              onChange={(e) => setDraft({ ...draft, public: e.currentTarget.checked })}
              aria-describedby="public-help"
            />
            {t.dashboard.listPublic}
          </label>
          <Help id="public-help">{t.dashboard.listPublicHelp}</Help>
        </div>

        {update.error && Object.keys(fields).length === 0 && <ErrorNotice error={update.error} />}
        <div className="row">
          <button type="submit" className="button" disabled={!dirty || update.isPending}>
            {update.isPending ? t.dashboard.saving : t.dashboard.save}
          </button>
          {update.isSuccess && !dirty && <span className="muted small">{t.dashboard.saved}</span>}
        </div>
      </form>
    </Section>
  );
}

function RemoveSection({ login }: { login: string }) {
  const [open, setOpen] = useState(false);
  const remove = useDeleteChannel();
  const navigate = useNavigate();
  const { t } = useI18n();

  return (
    <>
      <Section title={t.dashboard.deleteTitle}>
        <button type="button" className="button button--secondary" onClick={() => setOpen(true)}>
          {t.dashboard.deleteAll}
        </button>
      </Section>
      {open && (
        <DeleteChannelDialog
          title={t.dashboard.deleteTitle}
          intro={t.dashboard.deleteIntro}
          login={login}
          pending={remove.isPending}
          error={remove.error}
          onDelete={() => remove.mutate(undefined, { onSuccess: () => void navigate("/") })}
          onClose={() => setOpen(false)}
        />
      )}
    </>
  );
}
