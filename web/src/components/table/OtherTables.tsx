import { Button } from '@sthlabs/sephiro-preact/button';
import { momentOf } from '@/lib/ritual';
import { t } from '@/lib/stores/i18n';
import { playersOf } from '@/lib/stores/players';
import { selectedTable } from '@/lib/stores/ritual';
import { tunnels } from '@/lib/stores/tunnels';
import type { Tunnel } from '@/lib/types';
import { connectionPath, navigate } from '@/router';
import { MiniEngraving } from './Engraving';
import { playersLabel } from './shared';

/** What a table in the list is up to, or nothing when it is just saved. */
function note(tunnel: Tunnel): string {
  const players = playersOf(tunnel);
  switch (momentOf(tunnel, players)) {
    case 'session':
      return `${players} ${playersLabel(players)}`;
    case 'invite':
      return t('session_waiting');
    case 'opening':
      return t('table_opening');
    case 'closing':
      return t('table_closing');
    case 'failed':
      return t('error');
    default:
      return '';
  }
}

/** Every other table, open or saved. Picking one puts it in the middle. */
export function OtherTables({ current }: { current: string }) {
  const others = tunnels.value.filter((tunnel) => tunnel.id !== current);
  return (
    <nav class="ftm-others" aria-label={t('saved_tables')}>
      {others.map((tunnel) => {
        const text = note(tunnel);
        return (
          <Button
            key={tunnel.id}
            variant="quiet"
            motion="none"
            className="ftm-others__table"
            onClick={() => {
              selectedTable.value = tunnel.id;
            }}
          >
            <span class="ftm-others__text">
              <b>{tunnel.name}</b>
              {text && <small>{text}</small>}
            </span>
            <MiniEngraving name={tunnel.name} variant={tunnel.engraving} />
          </Button>
        );
      })}
      <Button
        variant="quiet"
        motion="none"
        className="ftm-others__new"
        data-alone={others.length === 0 ? '' : undefined}
        onClick={() => navigate(connectionPath())}
      >
        {t('new_connection')}
      </Button>
    </nav>
  );
}
