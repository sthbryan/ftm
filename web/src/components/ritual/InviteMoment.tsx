import { useEffect, useState } from 'preact/hooks';
import { AlertDialog } from '@zovaris/sephiro/alert-dialog';
import { Button } from '@zovaris/sephiro/button';
import { Tooltip } from '@zovaris/sephiro/tooltip';
import { ArrowRight, ArrowSquareOut, ChatText, Copy, Stop } from '@phosphor-icons/react';
import { now, useClock } from '@/lib/stores/clock';
import { t } from '@/lib/stores/i18n';
import { toast } from '@/lib/stores/toast';
import { markInvited } from '@/lib/stores/ritual';
import { stopTunnel } from '@/lib/stores/tunnels';
import { expiryLevel } from '@/lib/ritual';
import { formatDuration } from '@/lib/utils/duration';
import type { Tunnel } from '@/lib/types';
import { NotificationNudge } from '../NotificationNudge';
import { QrImage } from '../QrImage';
import { DecodeText } from '../DecodeText';
import { copyInvite, copyLink, copyQr, displayUrl, openLink } from './shared';
import { Ticket } from './Ticket';
import { AsciiDie } from './AsciiDie';
import { useMomentFocus } from './useMomentFocus';

/**
 * Moment three. The link and its QR at poster size, so the GM can read it out,
 * paste it or hold up a phone. Sending the invite is the one action the GM
 * takes here; copying the bare link stays next to it for the cases where only
 * that works.
 *
 * Closing asks first, in words a non-technical GM understands: the icon alone
 * says nothing about what happens to the players.
 */
export function InviteMoment({ tunnel }: { tunnel: Tunnel }) {
  useEffect(() => useClock(), []);
  const title = useMomentFocus<HTMLHeadingElement>();
  const [busy, setBusy] = useState(false);
  // The die from the opening lands on a 20 before the QR develops in its place.
  const [landed, setLanded] = useState(false);
  const [confirmStop, setConfirmStop] = useState(false);

  const url = tunnel.publicUrl ?? '';
  const remaining = tunnel.expiresAt ? tunnel.expiresAt - now.value : 0;
  const expiry = expiryLevel(remaining);

  // Closing tears the ticket first: the stub comes off along the perforation
  // and falls, then the table closes. Reduced motion skips straight to it.
  const [tearing, setTearing] = useState(false);

  async function stop() {
    setBusy(true);
    if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      setTearing(true);
      await new Promise((resolve) => setTimeout(resolve, 620));
    }
    try {
      await stopTunnel(tunnel.id);
    } catch (error) {
      // The table is still open: put the ticket back together.
      setTearing(false);
      toast.error((error as Error).message);
    }
    setBusy(false);
  }

  return (
    <section class="ftm-moment" aria-labelledby="invite-title">
      <Ticket
        label={tunnel.name}
        state={tearing ? 'tearing' : 'open'}
        stub={
          !landed ? (
            <AsciiDie mode="twenty" onSettled={() => setTimeout(() => setLanded(true), 260)} />
          ) : url ? (
            <>
              <Tooltip content={t('qr_copy')}>
                <Button
                  variant="quiet"
                  className="ftm-qr ftm-ticket__qr"
                  aria-label={t('qr_copy')}
                  onClick={() => void copyQr(url)}
                >
                  <QrImage value={url} size={176} fluid alt={t('qr_for_phones')} />
                </Button>
              </Tooltip>
              <span class="ftm-ticket__label">{t('qr_scan_short')}</span>
            </>
          ) : null
        }
      >
        <p class="ftm-ticket__eyebrow">
          <span class="ftm-dot" data-check="answers" aria-hidden="true" />
          {t('invite_title')}
        </p>
        <h1 ref={title} id="invite-title" class="ftm-ticket__world" tabIndex={-1}>
          {tunnel.name}
        </h1>
        <p class="ftm-url" title={url}>
          <DecodeText text={displayUrl(url)} duration={760} />
        </p>
        <p class="ftm-ticket__hint">{t('nothing_to_install')}</p>
        <div class="ftm-ticket__actions">
          <Button variant="primary" onClick={() => void copyInvite(tunnel)}>
            <ChatText size={16} />
            {t('invite_send')}
          </Button>
          <Button variant="secondary" onClick={() => void copyLink(tunnel)}>
            <Copy size={16} />
            {t('copy_link')}
          </Button>
        </div>
      </Ticket>

      <div class="flex flex-wrap items-center justify-center gap-x-3 gap-y-2 text-xs text-text-muted">
        {expiry !== 'none' && (
          <span
            class={`font-mono text-2xs tabular-nums ${expiry === 'soon' ? 'text-status-starting' : ''}`}
          >
            {t('card_expires', { 0: formatDuration(remaining) })}
          </span>
        )}
        <Button variant="quiet" size="sm" loading={busy} onClick={() => setConfirmStop(true)}>
          <Stop size={16} />
          {t('stop')}
        </Button>
        <Button variant="quiet" size="sm" onClick={() => markInvited(tunnel.id)}>
          {t('invite_done')}
          <ArrowRight size={16} />
        </Button>
      </div>

      <div class="flex justify-center">
        <NotificationNudge />
      </div>

      <details class="ftm-details">
        <summary>{t('details')}</summary>
        <div class="ftm-details__body">
          <Button variant="quiet" size="sm" onClick={() => void openLink(tunnel)}>
            <ArrowSquareOut size={16} />
            {t('open_link')}
          </Button>
        </div>
      </details>

      <AlertDialog
        open={confirmStop}
        onClose={() => setConfirmStop(false)}
        title={t('stop_title')}
        description={t('stop_body')}
        confirmLabel={t('stop_confirm')}
        cancelLabel={t('keep_open')}
        tone="danger"
        loading={busy}
        onConfirm={() => {
          setConfirmStop(false);
          void stop();
        }}
      />
    </section>
  );
}
