import { useState } from 'preact/hooks';
import { Button } from '@zovaris/sephiro/button';
import { ArrowClockwise, ClipboardText, PencilSimple } from '@phosphor-icons/react';
import { unlockSound } from '@/lib/sound';
import { t } from '@/lib/stores/i18n';
import { toast } from '@/lib/stores/toast';
import { startTunnel } from '@/lib/stores/tunnels';
import { providerErrorHint } from '@/lib/utils/providerError';
import { copyText } from '@/lib/utils/clipboard';
import type { Tunnel } from '@/lib/types';
import { attempt } from './shared';
import { AsciiDie } from './AsciiDie';

/**
 * When opening fails: what went wrong in plain words first, the raw error
 * behind Technical details, and two ways out. Copy the problem exists so a GM
 * who doesn't understand the error can still ask for help without guessing
 * what to paste.
 */
export function FailedMoment({ tunnel, onEdit }: { tunnel: Tunnel; onEdit: (id: string) => void }) {
  const [busy, setBusy] = useState(false);
  const hint = providerErrorHint(tunnel.errorMessage);
  const problem = [tunnel.name, hint ? t(hint) : '', tunnel.errorMessage ?? '']
    .filter(Boolean)
    .join('\n');

  async function retry() {
    unlockSound();
    setBusy(true);
    await attempt(() => startTunnel(tunnel.id));
    setBusy(false);
  }

  async function copyProblem() {
    if (await copyText(problem)) toast.success(t('problem_copied'));
    else toast.error(t('copy_failed'));
  }

  return (
    <section class="ftm-moment" aria-labelledby="failed-title">
      <AsciiDie mode="one" />
      <div class="flex max-w-full flex-col items-center">
        <h1 id="failed-title" class="ftm-title">
          {tunnel.name}
        </h1>
        <p class="m-0 mt-2 flex items-center gap-2 text-sm text-text" role="status">
          <span class="ftm-dot" data-check="failed" aria-hidden="true" />
          {hint ? t(hint) : t('hero_failed')}
        </p>
      </div>
      <div class="flex flex-wrap justify-center gap-2">
        <Button variant="primary" size="lg" className="ftm-hero-action" loading={busy} onClick={retry}>
          <ArrowClockwise size={20} />
          {t('retry')}
        </Button>
      </div>
      <details class="ftm-details">
        <summary>{t('error_details')}</summary>
        <div class="ftm-details__body">
          {tunnel.errorMessage && (
            <p class="m-0 max-w-[60ch] font-mono text-2xs break-words text-text-muted">
              {tunnel.errorMessage}
            </p>
          )}
          <Button variant="quiet" size="sm" onClick={() => void copyProblem()}>
            <ClipboardText size={16} />
            {t('copy_problem')}
          </Button>
          <Button variant="quiet" size="sm" onClick={() => onEdit(tunnel.id)}>
            <PencilSimple size={16} />
            {t('edit_connection')}
          </Button>
        </div>
      </details>
    </section>
  );
}
