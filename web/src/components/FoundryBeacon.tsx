import { useEffect } from 'preact/hooks';
import { Button } from '@sthlabs/sephiro-preact/button';
import { Popover } from '@sthlabs/sephiro-preact/popover';
import {
  checkFoundry,
  checkingPorts,
  foundryPorts,
  systemTitle,
  watchFoundry,
  worldOn,
  worldTitle,
} from '@/lib/stores/foundry';
import { t } from '@/lib/stores/i18n';
import { formatDuration } from '@/lib/utils/duration';

/**
 * Whether Foundry is running on this computer, always in sight in the header
 * and kept fresh every few seconds. Pressing it shows what Foundry says about
 * itself and checks again.
 */
export function FoundryBeacon() {
  useEffect(() => watchFoundry(), []);

  const found = foundryPorts.value;
  if (found === null) return null;

  const port = found[0];
  const status = port === undefined ? undefined : worldOn(port);
  const world = status?.active && status.world ? worldTitle(status.world) : '';
  const setup = status?.version !== undefined && !status.active;
  const state = port === undefined ? 'closed' : setup ? 'setup' : 'open';
  const label = state === 'closed' ? t('beacon_missing') : setup ? t('beacon_setup') : t('beacon_open');

  const facts: [string, string][] = [];
  if (status) {
    if (status.system && world) facts.push([t('beacon_system'), systemTitle(status.system)]);
    if (status.version) facts.push([t('beacon_version'), status.version]);
    facts.push([t('port'), String(status.port)]);
    // Foundry counts everyone in the world, the Gamemaster included.
    if (world) facts.push([t('beacon_players'), String(Math.max(0, status.users - 1))]);
    if (world && status.uptimeMs) facts.push([t('beacon_open_for'), formatDuration(status.uptimeMs)]);
  }

  return (
    <Popover
      asChild
      ariaLabel="Foundry"
      trigger={
        <Button variant="quiet" motion="none" className="ftm-beacon" data-foundry={state}>
          <span class="ftm-beacon__dot" aria-hidden="true" />
          {label}
        </Button>
      }
    >
      <div class="ftm-foundry">
        <p class="ftm-foundry__title">{world || label}</p>
        {state === 'closed' && <p>{t('beacon_missing_step')}</p>}
        {facts.length > 0 && (
          <dl>
            {facts.map(([term, value]) => (
              <div key={term}>
                <dt>{term}</dt>
                <dd>{value}</dd>
              </div>
            ))}
          </dl>
        )}
        <Button
          variant="quiet"
          motion="none"
          className="ftm-action"
          loading={checkingPorts.value}
          onClick={() => void checkFoundry()}
        >
          {t('foundry_recheck')}
        </Button>
      </div>
    </Popover>
  );
}
