import { useEffect, useRef, useState } from 'preact/hooks';
import { HoldButton } from '@sthlabs/sephiro-preact/hold-button';
import { dragRegion } from '@/lib/desktop';
import { momentOf } from '@/lib/ritual';
import { useClock, useNow } from '@/lib/stores/clock';
import { watchFoundry, watchPort } from '@/lib/stores/foundry';
import { t } from '@/lib/stores/i18n';
import { playersOf } from '@/lib/stores/players';
import { startTunnel, stopTunnel, tunnels } from '@/lib/stores/tunnels';
import type { Tunnel } from '@/lib/types';
import { formatElapsed } from '@/lib/utils/duration';
import { providerErrorHint } from '@/lib/utils/providerError';
import { queryParam } from '@/router';
import { attempt, copyQuietly } from './table/shared';
import { Action, Centre } from './table/TableView';

/**
 * The floating window: one table at a glance while the GM runs the game in
 * another. The same engraving, its name above and three actions below. The top
 * strip moves the window; closing takes a deliberate hold.
 */
export function MiniPanel() {
  useEffect(() => useClock(), []);

  const id = queryParam('id');
  const tunnel = tunnels.value.find((candidate) => candidate.id === id) ?? null;

  return (
    <div class="ftm-mini">
      <header {...dragRegion()}>
        <h1 title={tunnel?.name}>{tunnel?.name ?? 'ftm'}</h1>
      </header>
      {tunnel ? <Panel tunnel={tunnel} /> : <p class="ftm-mini__note">{t('pip_gone')}</p>}
    </div>
  );
}

function Panel({ tunnel }: { tunnel: Tunnel }) {
  const [copied, setCopied] = useState(false);
  const [qr, setQr] = useState(false);
  const [lasted, setLasted] = useState<string | null>(null);

  useEffect(() => watchFoundry(), []);
  useEffect(() => watchPort(tunnel.port), [tunnel.port]);

  const players = playersOf(tunnel);
  const moment = momentOf(tunnel, players);
  const open = moment === 'invite' || moment === 'session';
  const { startedAt } = tunnel;
  const elapsed = useNow(
    (time) => (open && startedAt ? formatElapsed(time - startedAt) : ''),
    [open, startedAt],
  );

  // Once it closes, the window says how long the table was open.
  const last = useRef('');
  if (elapsed) last.current = elapsed;
  useEffect(() => {
    if (open) setLasted(null);
    else if (moment === 'ready' && last.current) setLasted(last.current);
    if (!open) setQr(false);
  }, [open, moment]);

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 1500);
    return () => clearTimeout(timer);
  }, [copied]);

  const copy = () => void copyQuietly(tunnel.publicUrl ?? '').then(setCopied);
  const hint = providerErrorHint(tunnel.errorMessage);

  return (
    <>
      <Centre
        tunnel={tunnel}
        moment={moment}
        players={players}
        qr={qr && open}
        copied={copied}
        onStart={() => void attempt(() => startTunnel(tunnel.id))}
        onCopy={copy}
      />
      <footer>
        {open && (
          <>
            {moment === 'session' && (
              <span class="ftm-mini__clock">
                <span class="sr-only">{t('session_time')} </span>
                {elapsed}
              </span>
            )}
            <Action onClick={copy}>{t('session_link')}</Action>
            <Action pressed={qr} onClick={() => setQr(!qr)}>
              {qr ? t('hide') : 'QR'}
            </Action>
            <HoldButton
              variant="secondary"
              className="ftm-hold"
              holdLabel={t('keep_holding')}
              confirmedLabel={t('table_closing')}
              hint={t('pip_hold_stop')}
              onConfirm={() => void attempt(() => stopTunnel(tunnel.id))}
            >
              {t('close')}
            </HoldButton>
          </>
        )}
        {moment === 'failed' && <p>{hint ? t(hint) : t('hero_failed')}</p>}
        {moment === 'ready' && lasted && <p>{t('pip_closed_summary', { time: lasted })}</p>}
      </footer>
    </>
  );
}
