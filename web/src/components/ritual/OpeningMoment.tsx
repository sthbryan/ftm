import { useState } from 'preact/hooks';
import { Button } from '@zovaris/sephiro/button';
import { Progress } from '@zovaris/sephiro/progress';
import { t } from '@/lib/stores/i18n';
import { providerLabel } from '@/lib/stores/providers';
import { installProgress, stopTunnel } from '@/lib/stores/tunnels';
import { isInstallingState } from '@/lib/utils/status';
import type { Tunnel } from '@/lib/types';
import { attempt } from './shared';
import { useMomentFocus } from './useMomentFocus';
import { AsciiDie } from './AsciiDie';
import { BrailleBar } from './BrailleBar';
import { ProviderIcon } from './ProviderIcon';
import { Ticket } from './Ticket';

/**
 * Moment two. The provider binary downloading (first run only) and the tunnel
 * connecting, with real progress from the server and a way out. The ticket's
 * stub rolls a d20 drawn in ASCII meanwhile.
 */
export function OpeningMoment({ tunnel }: { tunnel: Tunnel }) {
  const [busy, setBusy] = useState(false);
  const title = useMomentFocus<HTMLHeadingElement>();
  const installing = isInstallingState(tunnel.state);
  const progress = installProgress.value[tunnel.provider];
  const provider = providerLabel(tunnel.provider);
  const percent = installing && progress ? Math.round(progress.percent) : undefined;

  async function cancel() {
    setBusy(true);
    await attempt(() => stopTunnel(tunnel.id));
    setBusy(false);
  }

  return (
    <section class="ftm-moment" aria-labelledby="opening-title" aria-busy="true">
      <Ticket label={tunnel.name} state="opening" stub={<AsciiDie mode="rolling" />}>
        <p class="ftm-ticket__eyebrow">
          <ProviderIcon provider={tunnel.provider} />
          {provider}
        </p>
        <h1 ref={title} id="opening-title" class="ftm-ticket__world" tabIndex={-1}>
          {tunnel.name}
        </h1>
        <div class="w-full max-w-96" aria-live="polite">
          {percent !== undefined ? (
            <div class="flex items-center gap-3">
              <BrailleBar percent={percent} label={t(tunnel.state)} />
              <span class="shrink-0 font-mono text-2xs tabular-nums text-text-muted">
                {percent}%
              </span>
            </div>
          ) : (
            <Progress label={t(tunnel.state)} size="sm" />
          )}
          <p class="m-0 mt-2.5 text-xs text-text-muted">
            {installing
              ? t('hero_installing', { 0: provider })
              : t('hero_connecting', { 0: provider })}
          </p>
          <p class="m-0 mt-1.5 text-2xs text-text-muted">{t('opening_keep_playing')}</p>
        </div>
        <div class="ftm-ticket__actions">
          <Button variant="secondary" loading={busy} onClick={cancel}>
            {t('cancel')}
          </Button>
        </div>
      </Ticket>
    </section>
  );
}
