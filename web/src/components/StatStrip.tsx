import { useEffect } from 'preact/hooks';
import { MetricCard } from '@zovaris/sephiro/metric-card';
import { Badge } from '@zovaris/sephiro/badge';
import { now, useClock } from '@/lib/stores/clock';
import { fleetSamples } from '@/lib/stores/history';
import { tunnels, tunnelsConnected, installProgress } from '@/lib/stores/tunnels';
import { t } from '@/lib/stores/i18n';
import { formatDuration } from '@/lib/utils/duration';
import { DitherChart } from './DitherChart';

const ACTIVE = ['online', 'starting', 'connecting'];

export function StatStrip() {
  useEffect(() => useClock(), []);

  const list = tunnels.value;
  const online = list.filter((tunnel) => tunnel.state === 'online');
  const active = list.filter((tunnel) => ACTIVE.includes(tunnel.state));
  const failing = list.filter((tunnel) => ['error', 'timeout'].includes(tunnel.state));
  const sessions = active.reduce((sum, tunnel) => sum + (tunnel.activeSessions ?? 0), 0);
  const players = active.reduce((sum, tunnel) => sum + (tunnel.visitors ?? 0), 0);

  const nextExpiry = online
    .filter((tunnel) => (tunnel.expiresAt ?? 0) > now.value)
    .sort((a, b) => (a.expiresAt ?? 0) - (b.expiresAt ?? 0))[0];

  const installing = list.find((tunnel) => tunnel.state === 'installing');

  const fleet = fleetSamples.value;
  const sessionTrend = fleet.map((sample) => sample.sessions);
  const onlineTrend = fleet.map((sample) => sample.online);

  const expiryMinutes = nextExpiry ? Math.max(0, (nextExpiry.expiresAt ?? 0) - now.value) / 60000 : 0;

  return (
    <section class="grid shrink-0 gap-3 sm:grid-cols-2 xl:grid-cols-3" aria-label={t('overview_online')}>
      <div class="ftm-rise" style={{ ['--i' as string]: 0 }}>
      <MetricCard
        label={t('overview_online')}
        value={`${online.length}/${list.length || 0}`}
        tone={online.length > 0 ? 'success' : 'muted'}
        footer={
          <div class="flex w-full flex-col gap-1.5">
            {onlineTrend.length > 1 && (
              <DitherChart
                series={[{ values: onlineTrend, tone: 'success' }]}
                height={36}
                label={t('overview_online')}
              />
            )}
            {failing.length > 0 && (
              <Badge variant="danger" size="sm">
                {failing.length} {t('overview_failing')}
              </Badge>
            )}
          </div>
        }
      />

      </div>
      <div class="ftm-rise" style={{ ['--i' as string]: 1 }}>
      <MetricCard
        label={t('overview_players')}
        value={String(players)}
        tone="accent"
        footer={
          <div class="flex w-full flex-col gap-1.5">
            {sessionTrend.length > 1 && (
              <DitherChart
                series={[{ values: sessionTrend, tone: 'accent' }]}
                height={36}
                label={t('overview_players')}
              />
            )}
            {active.length > 0 && (
              <span class="text-2xs text-text-muted">
                {sessions} {t('detail_sessions')}
              </span>
            )}
          </div>
        }
      />

      </div>
      <div class="ftm-rise" style={{ ['--i' as string]: 2 }}>
      <MetricCard
        label={nextExpiry ? t('overview_next_expiry', { name: nextExpiry.name }) : t('overview_idle')}
        value={nextExpiry ? formatDuration((nextExpiry.expiresAt ?? 0) - now.value) : '—'}
        tone={expiryMinutes > 0 && expiryMinutes < 5 ? 'danger' : 'muted'}
        footer={
          installing ? (
            <div class="w-full">
              <div class="h-1.5 w-full overflow-hidden rounded-full bg-border-light">
                <div
                  class="dither-bar h-full w-full origin-left rounded-full bg-status-installing transition-transform duration-200 ease-[cubic-bezier(0.23,1,0.32,1)]"
                  style={{
                    transform: `scaleX(${Math.min(1, Math.max(0, (installProgress.value[installing.provider]?.percent ?? 0) / 100))})`,
                  }}
                />
              </div>
            </div>
          ) : (
            !tunnelsConnected.value && (
              <span class="text-2xs text-text-muted">{t('overview_reconnecting')}</span>
            )
                      )
        }
      />
      </div>
    </section>
  );
}
