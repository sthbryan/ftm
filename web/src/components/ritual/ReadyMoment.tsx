import { useEffect, useState } from 'preact/hooks';
import { Button } from '@zovaris/sephiro/button';
import { ArrowClockwise, DoorOpen, PencilSimple, Plus } from '@phosphor-icons/react';
import { foundryCheck } from '@/lib/ritual';
import { unlockSound } from '@/lib/sound';
import {
  busyPorts,
  checkFoundry,
  checkingPorts,
  foundryPorts,
  scannedPorts,
  watchPort,
  worldOn,
  worldTitle,
} from '@/lib/stores/foundry';
import { t } from '@/lib/stores/i18n';
import { toast } from '@/lib/stores/toast';
import { startTunnel, updateTunnel } from '@/lib/stores/tunnels';
import type { Tunnel } from '@/lib/types';
import { ProviderIcon } from './ProviderIcon';
import { Ticket } from './Ticket';
import { AsciiDie } from './AsciiDie';
import { attempt } from './shared';
import { useMomentFocus } from './useMomentFocus';

/**
 * Moment one. The world about to be opened, whether Foundry answers on its
 * port, and one large action. Everything technical (the port, the provider,
 * editing the connection) sits behind Details, so a GM who doesn't care about
 * it never sees it: progressive disclosure, one action per screen.
 *
 * When Foundry isn't answering, the ticket says so in plain words and what to
 * do next, because information scent beats a diagnosis nobody can act on.
 */
export function ReadyMoment({
  tunnel,
  onCreate,
  onEdit,
}: {
  tunnel: Tunnel | null;
  onCreate: () => void;
  onEdit: (id: string) => void;
}) {
  const [busy, setBusy] = useState(false);
  const title = useMomentFocus<HTMLHeadingElement>();

  useEffect(() => {
    watchPort(tunnel?.port);
    return () => watchPort(undefined);
  }, [tunnel?.id, tunnel?.port]);

  if (!tunnel) {
    return (
      <section class="ftm-moment" aria-labelledby="ready-title">
        <AsciiDie mode="idle" />
        <div>
          <h1 ref={title} id="ready-title" class="ftm-title" tabIndex={-1}>
            {t('ready_empty_title')}
          </h1>
          <p class="m-0 mt-2 max-w-[44ch] text-sm text-text-muted">{t('ready_empty_body')}</p>
        </div>
        <ol class="ftm-steps">
          <li class="ftm-steps__item" data-current="">
            <span class="ftm-steps__number" aria-hidden="true">
              1
            </span>
            {t('step_foundry')}
          </li>
          <li class="ftm-steps__item">
            <span class="ftm-steps__number" aria-hidden="true">
              2
            </span>
            {t('step_open_table')}
          </li>
          <li class="ftm-steps__item">
            <span class="ftm-steps__number" aria-hidden="true">
              3
            </span>
            {t('step_send_link')}
          </li>
        </ol>
        <Button variant="primary" size="lg" className="ftm-hero-action" onClick={onCreate}>
          <Plus size={20} weight="bold" />
          {t('new_connection_action')}
        </Button>
      </section>
    );
  }

  const check = foundryCheck(tunnel.port, busyPorts.value, scannedPorts.value, foundryPorts.value);
  // Foundry is up, just not where this connection looks for it.
  const elsewhere =
    check !== 'answers' ? foundryPorts.value?.find((port) => port !== tunnel.port) : undefined;

  async function usePort(port: number) {
    if (!tunnel) return;
    await attempt(() => updateTunnel(tunnel.id, { localPort: port }));
  }

  async function open() {
    if (!tunnel) return;
    unlockSound();
    setBusy(true);
    // The failed moment explains what happened; a raw provider error here would
    // only be noise over it.
    try {
      await startTunnel(tunnel.id);
    } catch {
      toast.error(t('open_failed'));
    }
    setBusy(false);
  }

  // What Foundry says about itself on this port: the world it runs, or that
  // it sits on the setup screen with no world launched (players can't join).
  const status = check === 'answers' ? worldOn(tunnel.port) : undefined;
  const setupScreen = status?.version !== undefined && !status.active;
  const state = elsewhere
    ? t('foundry_elsewhere', { port: elsewhere })
    : status?.active && status.world
      ? t('foundry_world', { world: worldTitle(status.world) })
      : setupScreen
        ? t('foundry_setup')
        : t(`foundry_${check}`);
  // What the GM can do about it here, in one sentence, or nothing.
  const nextStep = elsewhere
    ? ''
    : check === 'answers'
      ? setupScreen
        ? t('foundry_setup_step')
        : ''
      : check === 'other'
        ? t('foundry_other_step')
        : t('foundry_silent_step');

  return (
    <section class="ftm-moment" aria-labelledby="ready-title">
      <Ticket
        label={tunnel.name}
        state="ready"
        stub={
          <>
            <span class="ftm-ticket__label inline-flex items-center gap-1.5">
              <span class="ftm-dot" data-check={setupScreen ? 'silent' : check} aria-hidden="true" />
              Foundry
            </span>
            <span class="ftm-ticket__note">{t('ticket_no_link_yet')}</span>
          </>
        }
      >
        <h1 ref={title} id="ready-title" class="ftm-ticket__world" tabIndex={-1}>
          {tunnel.name}
        </h1>
        <p class="ftm-ticket__facts" aria-live="polite">
          <span class="ftm-dot" data-check={setupScreen ? 'silent' : check} aria-hidden="true" />
          <span class={check === 'answers' && !setupScreen ? 'text-text' : ''}>{state}</span>
          {elsewhere !== undefined && (
            <Button variant="secondary" size="sm" onClick={() => void usePort(elsewhere)}>
              {t('foundry_use_port', { port: elsewhere })}
            </Button>
          )}
          {check !== 'answers' && elsewhere === undefined && (
            <Button
              variant="quiet"
              size="sm"
              loading={checkingPorts.value}
              onClick={() => void checkFoundry(tunnel.port)}
            >
              <ArrowClockwise size={14} />
              {t('foundry_recheck')}
            </Button>
          )}
        </p>
        {nextStep && <p class="ftm-ticket__hint">{nextStep}</p>}
        <div class="ftm-ticket__actions">
          <Button variant="primary" size="lg" loading={busy} onClick={open}>
            <DoorOpen size={18} />
            {t('open_table')}
          </Button>
        </div>
      </Ticket>

      <details class="ftm-details">
        <summary>{t('details')}</summary>
        <div class="ftm-details__body">
          <p class="m-0 flex items-center gap-2 text-xs text-text-muted">
            {t('port_label')}
            <span class="font-mono tabular-nums text-text">{tunnel.port}</span>
          </p>
          <p class="m-0 flex items-center gap-2 text-xs text-text-muted">
            <ProviderIcon provider={tunnel.provider} />
            {t(`provider_note_${tunnel.provider}`)}
          </p>
          <Button variant="quiet" size="sm" onClick={() => onEdit(tunnel.id)}>
            <PencilSimple size={16} />
            {t('edit_connection')}
          </Button>
        </div>
      </details>
    </section>
  );
}
