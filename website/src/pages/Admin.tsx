import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import {
  ADMIN_PAGE_SIZE,
  useAdminChannels,
  useAdminDeleteChannel,
  useAdminLiveSwitch,
  useMe,
} from "../api/hooks";
import type { AdminChannel } from "../api/types";
import { DeleteChannelDialog } from "../components/DeleteChannelDialog";
import { Avatar, ErrorNotice, LiveBadge, Skeleton } from "../components/ui";
import { useI18n } from "../i18n";
import { formatDate } from "../lib/format";
import { NotFound } from "./Legal";

/** Every channel for the admins of ADMIN_TWITCH_IDS. Others see the 404 page. */
export function Admin() {
  const me = useMe();
  if (me.isPending) {
    return (
      <div className="wrap section">
        <Skeleton head rows={12} />
      </div>
    );
  }
  if (me.error) {
    return (
      <div className="wrap section">
        <ErrorNotice error={me.error} retry={() => void me.refetch()} />
      </div>
    );
  }
  if (!me.data?.admin) return <NotFound />;
  return <AdminChannels ownId={me.data.channel.id} />;
}

function AdminChannels({ ownId }: { ownId: string }) {
  const [params, setParams] = useSearchParams();
  const [search, setSearch] = useState(params.get("q") ?? "");
  const [deleting, setDeleting] = useState<AdminChannel | null>(null);
  const { t } = useI18n();

  const q = params.get("q") ?? "";
  const page = Math.max(1, Number(params.get("page")) || 1);
  const list = useAdminChannels(q, (page - 1) * ADMIN_PAGE_SIZE);
  const live = useAdminLiveSwitch();
  const total = list.data?.total ?? 0;
  const pages = Math.max(1, Math.ceil(total / ADMIN_PAGE_SIZE));

  const set = (next: Record<string, string | undefined>) => {
    const p = new URLSearchParams(params);
    for (const [k, v] of Object.entries(next)) {
      if (v) p.set(k, v);
      else p.delete(k);
    }
    setParams(p);
  };

  return (
    <div className="wrap section admin">
      <h1>{t.admin.title}</h1>

      <form
        className="board-search"
        onSubmit={(e) => {
          e.preventDefault();
          set({ q: search.trim(), page: undefined });
        }}
      >
        <label className="visually-hidden" htmlFor="admin-q">
          {t.admin.search}
        </label>
        <input
          id="admin-q"
          type="search"
          placeholder={t.admin.search}
          value={search}
          maxLength={50}
          onChange={(e) => setSearch(e.currentTarget.value)}
        />
      </form>

      {live.error && <ErrorNotice error={live.error} />}
      {deleting && (
        <DeleteChannel key={deleting.id} channel={deleting} onDone={() => setDeleting(null)} />
      )}

      {!list.data ? (
        list.error ? (
          <ErrorNotice error={list.error} retry={() => void list.refetch()} />
        ) : (
          <Skeleton rows={12} />
        )
      ) : list.data.items.length === 0 ? (
        <p className="muted">{t.admin.none}</p>
      ) : (
        <>
          <div className="table-scroll">
            <table className="table admin-table">
              <thead>
                <tr>
                  <th scope="col">{t.admin.channel}</th>
                  <th scope="col">{t.admin.id}</th>
                  <th scope="col">{t.admin.stream}</th>
                  <th scope="col">{t.admin.chat}</th>
                  <th scope="col">{t.admin.blockVote}</th>
                  <th scope="col">{t.admin.listed}</th>
                  <th scope="col">{t.admin.created}</th>
                  <th scope="col">
                    <span className="visually-hidden">{t.admin.actions}</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.data.items.map((c) => (
                  <ChannelRow
                    key={c.id}
                    channel={c}
                    own={c.id === ownId}
                    busy={live.isPending && live.variables.id === c.id}
                    onLive={() => live.mutate({ id: c.id, live: !c.isLive })}
                    onDelete={() => setDeleting(c)}
                  />
                ))}
              </tbody>
            </table>
          </div>
          {pages > 1 && (
            <nav className="pager" aria-label={t.channel.pages}>
              <button
                type="button"
                className="button button--secondary button--small"
                disabled={page <= 1}
                onClick={() => set({ page: String(page - 1) })}
              >
                {t.channel.previous}
              </button>
              <span className="muted small">{t.channel.pageOf(page, pages)}</span>
              <button
                type="button"
                className="button button--secondary button--small"
                disabled={page >= pages}
                onClick={() => set({ page: String(page + 1) })}
              >
                {t.channel.next}
              </button>
            </nav>
          )}
        </>
      )}
    </div>
  );
}

function ChannelRow({
  channel: c,
  own,
  busy,
  onLive,
  onDelete,
}: {
  channel: AdminChannel;
  own: boolean;
  busy: boolean;
  onLive: () => void;
  onDelete: () => void;
}) {
  const { t, lang } = useI18n();
  const liveAction = c.isLive ? t.dashboard.endStream : t.dashboard.goLive;
  return (
    <tr>
      <td>
        <span className="admin-table__channel">
          <Avatar src={c.profileImage} name={c.displayName} size={28} />
          <span>
            <Link to={`/c/${c.login}`}>{c.displayName}</Link>
            <br />
            <a className="muted small" href={`https://twitch.tv/${c.login}`}>
              {c.login}
            </a>
          </span>
        </span>
      </td>
      <td>
        <code className="plain">{c.id}</code>
      </td>
      <td>
        <span className="admin-table__stream">
          {c.isLive ? <LiveBadge live /> : <span className="muted small">{t.ui.offline}</span>}
          <button
            type="button"
            className="button button--quiet button--icon"
            disabled={busy}
            onClick={onLive}
            aria-label={liveAction}
            title={`${liveAction}. ${t.admin.liveHelp}`}
          >
            <Icon path={c.isLive ? STOP : PLAY} />
          </button>
        </span>
      </td>
      <td>
        <span className="admin-table__status">
          <span className="status-line small">
            <span className={`dot dot--${c.chatSubscription}`} aria-hidden="true" />
            {t.admin.chatStatus[c.chatSubscription] ?? c.chatSubscription}
          </span>
          {!c.authorizedAt && <span className="muted small">{t.admin.legacy}</span>}
        </span>
      </td>
      <td>{c.blockVoteConnected ? t.admin.yes : t.admin.no}</td>
      <td>{c.public ? t.admin.yes : t.admin.no}</td>
      <td className="muted small">{formatDate(c.createdAt, lang, false)}</td>
      <td>
        {!own && (
          <button
            type="button"
            className="button button--quiet button--icon"
            onClick={onDelete}
            aria-label={t.admin.delete}
            title={t.admin.delete}
          >
            <Icon path={TRASH} />
          </button>
        )}
      </td>
    </tr>
  );
}

const PLAY = "M7 4.5v15l12-7.5z";
const STOP = "M6 6h12v12H6z";
const TRASH = "M4 7h16M10 11v6M14 11v6M5 7l1 13h12l1-13M9 7V4h6v3";

function Icon({ path }: { path: string }) {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={path} />
    </svg>
  );
}

function DeleteChannel({ channel, onDone }: { channel: AdminChannel; onDone: () => void }) {
  const remove = useAdminDeleteChannel();
  const { t } = useI18n();
  return (
    <DeleteChannelDialog
      title={t.admin.deleteTitle(channel.displayName)}
      login={channel.login}
      pending={remove.isPending}
      error={remove.error}
      onDelete={() => remove.mutate(channel.id, { onSuccess: onDone })}
      onClose={onDone}
    />
  );
}
