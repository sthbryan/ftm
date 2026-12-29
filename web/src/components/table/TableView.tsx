import { useEffect, useRef, useState } from 'preact/hooks';
import { AlertDialog } from '@sthlabs/sephiro-preact/alert-dialog';
import { Button } from '@sthlabs/sephiro-preact/button';
import { Dialog } from '@sthlabs/sephiro-preact/dialog';
import type { Renderable } from '@sthlabs/sephiro-preact';
import { HOLE, HOLE_QR } from '@/lib/engraving';
import { pipApi, statusApi } from '@/lib/api';
import { expiryLevel, foundryCheck, momentOf, type Moment } from '@/lib/ritual';
import { unlockSound } from '@/lib/sound';
import { useClock, useNow } from '@/lib/stores/clock';
import {
  busyPorts,
  checkFoundry,
  checkingPorts,
  foundryPorts,
  scannedPorts,
  systemTitle,
  watchPort,
  worldOn,
  worldTitle,
} from '@/lib/stores/foundry';
import { t } from '@/lib/stores/i18n';
import { playersOf } from '@/lib/stores/players';
import { providerLabel } from '@/lib/stores/providers';
import { selectedTable } from '@/lib/stores/ritual';
import { toast } from '@/lib/stores/toast';
import { installProgress, startTunnel, stopTunnel, tunnelsConnected, updateTunnel } from '@/lib/stores/tunnels';
import type { Tunnel } from '@/lib/types';
import { formatElapsed } from '@/lib/utils/duration';
import { openDocumentPip, supportsDocumentPip } from '@/lib/utils/pip';
import { providerErrorHint } from '@/lib/utils/providerError';
import { isInstallingState } from '@/lib/utils/status';
import { connectionPath, navigate } from '@/router';
import { LogsPanel } from '../LogsPanel';
import { NotificationNudge } from '../NotificationNudge';
import { Disc, DiscCount, DiscWord } from './Disc';
import type { EngravingLook } from './Engraving';
import { OtherTables } from './OtherTables';
import { QrCode } from './QrCode';
import {
  attempt,
  copyInvite,
  copyLink,
  copyQuietly,
  copyQr,
  copyWithToast,
  displayUrl,
  openLink,
  playersLabel,
  sinceLabel,
  untilLabel,
} from './shared';

const LOOKS: Record<Moment, EngravingLook> = {
  ready: 'idle',
  opening: 'opening',
  invite: 'idle',
  session: 'session',
  closing: 'idle',
  failed: 'broken',
};

/** Failures where another provider is a way out, not just the same one again. */
const PROVIDER_HINTS = new Set(['error_hint_rate_limit', 'error_hint_network', 'error_hint_auth']);

let nativePipCache: Promise<boolean> | null = null;

function nativePip(): Promise<boolean> {
  nativePipCache ??= statusApi
    .get()
    .then((status) => status.nativePip === true)
    .catch(() => false);
  return nativePipCache;
}

/** What stands between this table and its players on Foundry's side, if anything. */
function foundryProblem(tunnel: Tunnel): { text: string; port?: number } | null {
  const check = foundryCheck(tunnel.port, busyPorts.value, scannedPorts.value, foundryPorts.value);
  if (check === 'unknown') return null;
  if (check === 'answers') {
    const status = worldOn(tunnel.port);
    return status?.version !== undefined && !status.active ? { text: t('foundry_setup') } : null;
  }
  const elsewhere = foundryPorts.value?.find((port) => port !== tunnel.port);
  if (elsewhere !== undefined) return { text: t('foundry_elsewhere', { port: elsewhere }), port: elsewhere };
  return { text: check === 'other' ? t('foundry_other', { port: tunnel.port }) : t('foundry_silent') };
}

/** Under the name: the system, plus the world when it isn't the table's own name. */
function subtitle(tunnel: Tunnel): string {
  const status = worldOn(tunnel.port);
  if (!status?.active) return providerLabel(tunnel.provider);
  const world = status.world ? worldTitle(status.world) : '';
  const system = status.system ? systemTitle(status.system) : '';
  const other = world.toLowerCase() === tunnel.name.toLowerCase() ? '' : world;
  return [other, system].filter(Boolean).join(', ');
}

/**
 * One table, in one composition that never moves: its name on the left, the
 * engraving in the middle with the one action or fact that matters now, what
 * is known about it on the right and the rest of the actions below. Opening,
 * sharing, playing and failing only change what is inside.
 */
export function TableView({ tunnel }: { tunnel: Tunnel }) {
  useEffect(() => useClock(), []);
  useEffect(() => {
    watchPort(tunnel.port);
    return () => watchPort(undefined);
  }, [tunnel.port]);

  const players = playersOf(tunnel);
  const moment = momentOf(tunnel, players);
  const url = tunnel.publicUrl ?? '';
  const open = moment === 'invite' || moment === 'session';

  const [qr, setQr] = useState(false);
  const [copied, setCopied] = useState(false);
  const [dialog, setDialog] = useState<'close' | 'logs' | 'error' | null>(null);
  const showQr = qr && open && url !== '';

  useEffect(() => {
    if (!open) setQr(false);
  }, [open]);

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 1500);
    return () => clearTimeout(timer);
  }, [copied]);

  // Pressing the disc often replaces it (Open becomes Opening): when focus is
  // lost that way it goes to the name, so the keyboard carries on from here.
  const title = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    if (document.activeElement === document.body) title.current?.focus({ preventScroll: true });
  }, [moment, showQr]);

  // The panel stopped answering: freeze instead of showing what can't be known.
  const everLive = useRef(false);
  if (tunnelsConnected.value) everLive.current = true;
  const stale = open && everLive.current && !tunnelsConnected.value;
  const { startedAt } = tunnel;
  const clock = useNow((time) => formatElapsed(startedAt ? time - startedAt : 0), [startedAt]);
  const elapsed = useRef(clock);
  if (!stale) elapsed.current = clock;

  const problem = moment === 'ready' ? foundryProblem(tunnel) : null;
  const hint = moment === 'failed' ? providerErrorHint(tunnel.errorMessage) : null;

  function start() {
    unlockSound();
    selectedTable.value = tunnel.id;
    // A failure shows in place, in plain words; a toast would only repeat it.
    void startTunnel(tunnel.id).catch(() => undefined);
  }

  const edit = () => navigate(connectionPath(tunnel.id));

  return (
    <section class="ftm-table" aria-labelledby="table-title" data-moment={moment} data-stale={stale ? '' : undefined}>
      <div class="ftm-table__stage" data-dim={problem ? '' : undefined}>
        <div class="ftm-table__name">
          <h1 ref={title} id="table-title" tabIndex={-1}>
            {tunnel.name}
          </h1>
          <p>{subtitle(tunnel)}</p>
          {(moment === 'ready' || moment === 'failed') && (
            <Button
              variant="quiet"
              motion="none"
              className="ftm-text-action"
              aria-label={t('edit_table', { name: tunnel.name })}
              onClick={edit}
            >
              {t('edit')}
            </Button>
          )}
        </div>

        <Centre
          tunnel={tunnel}
          moment={moment}
          players={players}
          qr={showQr}
          copied={copied}
          onStart={start}
          onCopy={() => void copyQuietly(tunnel.publicUrl ?? '').then(setCopied)}
        />

        <div class="ftm-table__side">
          <About tunnel={tunnel} moment={moment} stale={stale} elapsed={elapsed.current} hint={hint} />
          {moment !== 'opening' && <OtherTables current={tunnel.id} />}
        </div>
      </div>

      {moment === 'invite' && <NotificationNudge />}

      <footer class="ftm-actions">
        {problem && (
          <>
            <p role="status">{problem.text}</p>
            {problem.port !== undefined ? (
              <Action
                strong
                onClick={() => void attempt(() => updateTunnel(tunnel.id, { localPort: problem.port }))}
              >
                {t('foundry_use_port', { port: problem.port })}
              </Action>
            ) : (
              <Action strong loading={checkingPorts.value} onClick={() => void checkFoundry(tunnel.port)}>
                {t('foundry_recheck')}
              </Action>
            )}
          </>
        )}
        {moment === 'invite' && <Action onClick={() => void copyInvite(tunnel)}>{t('copy_invite')}</Action>}
        {moment === 'session' && <Action onClick={() => void copyLink(tunnel)}>{t('copy_link')}</Action>}
        {open && (
          <Action pressed={showQr} onClick={() => setQr(!qr)}>
            {showQr ? t('qr_hide') : t('qr_show')}
          </Action>
        )}
        {moment === 'session' && (
          <>
            <FloatingWindow id={tunnel.id} />
            <Action onClick={() => setDialog('logs')}>{t('session_logs')}</Action>
          </>
        )}
        {open && <Action onClick={() => setDialog('close')}>{t('close_table')}</Action>}
        {moment === 'failed' && (
          <>
            {hint !== null && PROVIDER_HINTS.has(hint) && <Action onClick={edit}>{t('switch_provider')}</Action>}
            <Action onClick={() => setDialog('error')}>{t('show_error')}</Action>
          </>
        )}
      </footer>

      <Dialog
        open={dialog === 'logs'}
        onClose={() => setDialog(null)}
        title={t('session_logs')}
        closeLabel={t('close')}
        className="ftm-wide-dialog"
      >
        <LogsPanel tunnelId={tunnel.id} state={tunnel.state} />
      </Dialog>
      <ErrorDialog tunnel={tunnel} hint={hint} open={dialog === 'error'} onClose={() => setDialog(null)} />
      <AlertDialog
        open={dialog === 'close'}
        onClose={() => setDialog(null)}
        title={t('stop_title')}
        description={t('stop_body')}
        confirmLabel={t('close_table')}
        cancelLabel={t('keep_open')}
        tone="danger"
        onConfirm={() => {
          setDialog(null);
          void attempt(() => stopTunnel(tunnel.id));
        }}
      />
    </section>
  );
}

/** What the middle says in each moment. Shared with the floating window. */
export function Centre({
  tunnel,
  moment,
  players,
  qr,
  copied,
  onStart,
  onCopy,
}: {
  tunnel: Tunnel;
  moment: Moment;
  players: number;
  qr: boolean;
  copied: boolean;
  onStart: () => void;
  onCopy: () => void;
}) {
  const rings = {
    name: tunnel.name,
    variant: tunnel.engraving,
    players,
    look: LOOKS[moment],
    hole: qr ? HOLE_QR : HOLE,
  };
  if (qr && tunnel.publicUrl) {
    const link = tunnel.publicUrl;
    return (
      <Disc {...rings} paper label={t('qr_copy')} onPress={() => void copyQr(link)}>
        <span key="qr" class="ftm-disc__fade">
          <QrCode value={link} />
        </span>
      </Disc>
    );
  }
  switch (moment) {
    case 'ready':
    case 'failed':
      return (
        <Disc {...rings} onPress={onStart}>
          <DiscWord>{moment === 'failed' ? t('retry') : t('open')}</DiscWord>
        </Disc>
      );
    case 'invite':
      return (
        <Disc {...rings} onPress={onCopy}>
          <span role="status">
            <DiscWord>{copied ? t('copied') : t('copy_link')}</DiscWord>
          </span>
        </Disc>
      );
    case 'session':
      return (
        <Disc {...rings}>
          <DiscCount value={players} unit={playersLabel(players)} />
        </Disc>
      );
    case 'closing':
      return (
        <Disc {...rings}>
          <DiscWord muted>{t('table_closing')}</DiscWord>
        </Disc>
      );
    default:
      return (
        <Disc {...rings}>
          <Opening tunnel={tunnel} />
        </Disc>
      );
  }
}

function Opening({ tunnel }: { tunnel: Tunnel }) {
  const [cancelling, setCancelling] = useState(false);
  const installing = isInstallingState(tunnel.state);
  const percent = installing ? installProgress.value[tunnel.provider]?.percent : undefined;

  async function cancel() {
    setCancelling(true);
    await attempt(() => stopTunnel(tunnel.id));
    setCancelling(false);
  }

  return (
    <>
      <span role="status">
        <DiscWord muted>{installing ? t('downloading') : t('table_opening')}</DiscWord>
      </span>
      {percent !== undefined && <span class="ftm-disc__unit">{Math.round(percent)}%</span>}
      <Button variant="quiet" motion="none" className="ftm-action" loading={cancelling} onClick={() => void cancel()}>
        {t('cancel')}
      </Button>
    </>
  );
}

/** The right-hand side: the link, the clock or what went wrong. */
function About({
  tunnel,
  moment,
  stale,
  elapsed,
  hint,
}: {
  tunnel: Tunnel;
  moment: Moment;
  stale: boolean;
  /** Already written as `h:mm`. */
  elapsed: string;
  hint: string | null;
}) {
  const { expiresAt } = tunnel;
  const soon = useNow((time) => Boolean(expiresAt) && expiryLevel((expiresAt ?? 0) - time) === 'soon', [expiresAt]);
  const until = expiresAt ? <p data-soon={soon ? '' : undefined}>{untilLabel(expiresAt)}</p> : null;

  if (moment === 'opening' && isInstallingState(tunnel.state)) {
    return <p class="ftm-table__say">{t('hero_installing', { 0: providerLabel(tunnel.provider) })}</p>;
  }
  if (moment === 'invite') {
    return (
      <div>
        <Button
          variant="quiet"
          motion="none"
          className="ftm-table__link"
          aria-label={t('open_link')}
          title={t('open_link')}
          onClick={() => void openLink(tunnel)}
        >
          {displayUrl(tunnel.publicUrl)}
        </Button>
        {stale ? <p>{t('connection_lost')}</p> : until}
      </div>
    );
  }
  if (moment === 'session') {
    return (
      <div>
        <p class="ftm-table__clock">
          <span class="sr-only">{t('session_time')} </span>
          {elapsed}
        </p>
        {stale ? (
          <p role="status">{t('connection_lost')}</p>
        ) : (
          (until ?? (tunnel.startedAt ? <p>{sinceLabel(tunnel.startedAt)}</p> : null))
        )}
      </div>
    );
  }
  if (moment === 'failed') {
    return (
      <p class="ftm-table__say" role="status">
        {hint ? t(hint) : t('hero_failed')}
      </p>
    );
  }
  return null;
}

export function Action({
  children,
  onClick,
  strong = false,
  loading = false,
  pressed,
}: {
  children: Renderable;
  onClick: () => void;
  strong?: boolean;
  loading?: boolean;
  pressed?: boolean;
}) {
  return (
    <Button
      variant="quiet"
      motion="none"
      className="ftm-action"
      data-strong={strong ? '' : undefined}
      loading={loading}
      aria-pressed={pressed}
      onClick={onClick}
    >
      {children}
    </Button>
  );
}

function FloatingWindow({ id }: { id: string }) {
  const [native, setNative] = useState(false);
  useEffect(() => {
    void nativePip().then(setNative);
  }, []);
  if (!native && !supportsDocumentPip()) return null;

  async function open() {
    try {
      if (native) await pipApi.open(id);
      else await openDocumentPip(id);
    } catch {
      toast.error(t('pip_failed'));
    }
  }

  return <Action onClick={() => void open()}>{t('pip_open')}</Action>;
}

/** The provider's own words, for whoever the GM asks for help. */
function ErrorDialog({
  tunnel,
  hint,
  open,
  onClose,
}: {
  tunnel: Tunnel;
  hint: string | null;
  open: boolean;
  onClose: () => void;
}) {
  const problem = [tunnel.name, hint ? t(hint) : '', tunnel.errorMessage ?? ''].filter(Boolean).join('\n');
  return (
    <Dialog
      open={open}
      onClose={onClose}
      title={tunnel.name}
      description={hint ? t(hint) : t('hero_failed')}
      closeLabel={t('close')}
      className="ftm-wide-dialog"
      footer={
        <Button variant="secondary" onClick={() => void copyWithToast(problem, 'problem_copied')}>
          {t('copy_problem')}
        </Button>
      }
    >
      {tunnel.errorMessage && <p class="ftm-error-text">{tunnel.errorMessage}</p>}
    </Dialog>
  );
}
