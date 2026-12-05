import { useEffect, useState } from 'preact/hooks';
import { IconButton } from '@zovaris/sephiro/icon-button';
import { Button } from '@zovaris/sephiro/button';
import { EmptyState } from '@zovaris/sephiro/empty-state';
import { RunMatrix, type RunState } from '@zovaris/sephiro/run-matrix';
import {
  ArrowsOutSimple,
  Check,
  Copy,
  MouseSimple,
  PencilSimple,
  Play,
  QrCode as QrIcon,
  Stop,
  Trash,
} from '@phosphor-icons/react';
import { statusApi, pipApi } from '@/lib/api';
import { now, useClock } from '@/lib/stores/clock';
import { historyFor } from '@/lib/stores/history';
import { providerLabel } from '@/lib/stores/providers';
import { startTunnel, stopTunnel, tunnelsConnected } from '@/lib/stores/tunnels';
import { isInstallingState } from '@/lib/utils/status';
import { t } from '@/lib/stores/i18n';
import { toast } from '@/lib/stores/toast';
import { copyText } from '@/lib/utils/clipboard';
import { formatDuration } from '@/lib/utils/duration';
import { supportsDocumentPip, openDocumentPip } from '@/lib/utils/pip';
import { isRunningState } from '@/lib/utils/status';
import type { Tunnel } from '@/lib/types';
import { LogsPanel } from './LogsPanel';
import { QrDialog } from './QrDialog';
import { StatusBadge } from './StatusPill';
import { DitherChart } from './DitherChart';
import { DitherField } from './DitherField';

function runState(state: string): RunState {
  if (state === 'online') return 'passed';
  if (['error', 'timeout'].includes(state)) return 'failed';
  if (['stopped', 'offline', 'need_installing'].includes(state)) return 'skipped';
  return 'running';
}

export function TunnelDetail({
  tunnel,
  onEdit,
  onDelete,
}: {
  tunnel: Tunnel | null;
  onEdit: (id: string) => void;
  onDelete: (tunnel: Tunnel) => void;
}) {
  useEffect(() => useClock(), []);

  const [copied, setCopied] = useState(false);
  const [qrOpen, setQrOpen] = useState(false);
  const [nativePip, setNativePip] = useState(false);

  useEffect(() => {
    statusApi
      .get()
      .then((status) => setNativePip(status.nativePip === true))
      .catch(() => setNativePip(false));
  }, []);

  const pipAvailable = nativePip || supportsDocumentPip();

  async function openPip() {
    if (!tunnel) return;
    try {
      if (nativePip) await pipApi.open(tunnel.id);
      else await openDocumentPip(tunnel.id);
    } catch {
      toast.error(t('pip_failed'));
    }
  }

  async function toggle() {
    if (!tunnel) return;
    try {
      if (running) await stopTunnel(tunnel.id);
      else await startTunnel(tunnel.id);
    } catch (error) {
      toast.error((error as Error).message);
    }
  }

  async function copy() {
    if (!tunnel?.publicUrl) return;
    if (!(await copyText(tunnel.publicUrl))) {
      toast.error(t('copy_failed'));
      return;
    }
    toast.success(t('overview_copied'));
    setCopied(true);
    setTimeout(() => setCopied(false), 3000);
  }

  const running = tunnel ? isRunningState(tunnel.state) : false;
  const stale = running && !tunnelsConnected.value;
  const uptime =
    tunnel?.startedAt && running && !stale ? formatDuration(now.value - tunnel.startedAt) : '';
  const remaining = tunnel?.expiresAt && running ? tunnel.expiresAt - now.value : 0;

  const history = tunnel ? historyFor(tunnel.id).slice(-24) : [];
  const runs = history.map((sample) => runState(sample.state));
  const categories = history.map((sample) =>
    new Date(sample.at).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }),
  );

  const installing = tunnel ? isInstallingState(tunnel.state) : false;

  return (
    <section class="sph-card relative overflow-hidden" aria-label={t('detail_title')}>
      {!tunnel ? (
        <div class="p-3.5">
          <EmptyState
            compact
            icon={<MouseSimple size={20} />}
            title={t('detail_empty')}
          />
        </div>
      ) : (
        <div class="relative flex flex-col gap-4 p-5">
          <DitherField
            className="dither-field--hero pointer-events-none absolute inset-x-0 top-0 h-44 w-full"
            field="caustics"
            strength={0.55}
            horizon={0}
          />
          <div class="relative flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0">
              <h3 class="font-serif m-0 truncate text-2xl leading-tight font-semibold text-text" title={tunnel.name}>
                {tunnel.name}
              </h3>
              <p class="m-0 mt-1 text-2xs text-text-muted">
                {providerLabel(tunnel.provider)} ·{' '}
                <span class="font-mono">localhost:{tunnel.port}</span>
                {uptime && <> · <span class="font-mono tabular-nums">{uptime}</span></>}
                {remaining > 0 && <> · {t('detail_expires')} <span class="font-mono tabular-nums">{formatDuration(remaining)}</span></>}
              </p>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
              <StatusBadge state={tunnel.state} />
              {pipAvailable && (
                <IconButton label={t('pip_open')} size="sm" icon={<ArrowsOutSimple size={15} />} onClick={openPip} />
              )}
              <IconButton
                label={t('edit')}
                size="sm"
                icon={<PencilSimple size={15} />}
                disabled={running}
                onClick={() => onEdit(tunnel.id)}
              />
              <IconButton
                label={t('delete')}
                size="sm"
                icon={<Trash size={15} className="text-text-error" />}
                disabled={running}
                onClick={() => onDelete(tunnel)}
              />
            </div>
          </div>

          <div class="relative flex flex-wrap items-center gap-2">
            {tunnel.publicUrl && (
              <div class="sph-well flex min-w-0 flex-1 items-center rounded-[var(--sph-radius-sm)] py-1 pr-1 pl-2.5">
                <span class="min-w-0 flex-1 truncate font-mono text-xs text-url-text" title={tunnel.publicUrl}>
                  {tunnel.publicUrl}
                </span>
                <Button variant="primary" size="sm" onClick={copy}>
                  {copied ? <Check size={14} /> : <Copy size={14} />}
                  {copied ? t('link_copied') : t('copy_link')}
                </Button>
                <Button variant="secondary" size="sm" onClick={() => setQrOpen(true)}>
                  <QrIcon size={14} />
                  <span class="max-sm:hidden">{t('qr_for_phones')}</span>
                </Button>
              </div>
            )}
            <Button
              variant={running ? 'secondary' : 'primary'}
              onClick={toggle}
              disabled={installing || tunnel.state === 'stopping'}
            >
              {running ? <Stop size={15} weight="fill" /> : <Play size={15} weight="fill" />}
              {installing ? t('wait') : tunnel.state === 'stopping' ? t('stopping') : running ? t('stop') : t('start')}
            </Button>
          </div>

          <div class="relative flex flex-wrap gap-1.5 text-2xs">
            <span class="sph-badge" data-size="sm" data-variant="neutral">
              {t('status_label')}:{' '}<span class="font-medium text-text">{t(tunnel.state)}</span>
            </span>
            {stale && (
              <span class="sph-badge" data-size="sm" data-variant="danger">{t('connection_lost')}</span>
            )}
            {running && (
              <>
                <span class="sph-badge" data-size="sm" data-variant="neutral">
                  {t('detail_sessions')}{' '}<span class="font-mono tabular-nums text-text">{tunnel.activeSessions ?? 0}</span>
                </span>
                <span class="sph-badge" data-size="sm" data-variant="neutral">
                  {t('detail_visitors')}{' '}<span class="font-mono tabular-nums text-text">{tunnel.visitors ?? 0}</span>
                </span>
              </>
            )}
          </div>

          {history.length >= 8 && (
            <div class="relative">
              <p class="m-0 mb-1.5 text-2xs text-text-muted">
                {t('detail_sessions')} · {categories[0]} → {categories[categories.length - 1]}
              </p>
              <DitherChart
                series={[
                  {
                    values: history.map((sample) => sample.sessions),
                    tone: 'accent',
                  },
                  {
                    values: history.map((sample) => sample.visitors),
                    tone: 'success',
                  },
                ]}
                height={112}
                label={t('detail_sessions')}
              />
            </div>
          )}

          <div class="relative grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)]">
            {runs.length >= 6 && (
              <div>
                <RunMatrix
                  label={t('overview_uptime')}
                  compact
                  rows={[
                    {
                      id: tunnel.id,
                      label: t('detail_uptime'),
                      detail: uptime,
                      runs,
                    },
                  ]}
                />
              </div>
            )}
            <LogsPanel tunnelId={tunnel.id} state={tunnel.state} />
          </div>
        </div>
      )}

      <QrDialog open={qrOpen} url={tunnel?.publicUrl ?? ''} onClose={() => setQrOpen(false)} />
    </section>
  );
}
