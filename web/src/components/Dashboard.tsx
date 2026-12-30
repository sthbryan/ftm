import { useEffect } from 'preact/hooks';
import { Button } from '@sthlabs/sephiro-preact/button';
import { EmptyState } from '@sthlabs/sephiro-preact/empty-state';
import { Spinner } from '@sthlabs/sephiro-preact/spinner';
import { momentOf, tableOnStage } from '@/lib/ritual';
import { t } from '@/lib/stores/i18n';
import { playersOf } from '@/lib/stores/players';
import { selectedTable, watchSession } from '@/lib/stores/ritual';
import { retryTunnels, tunnels, tunnelsError, tunnelsLoading } from '@/lib/stores/tunnels';
import { connectionPath, navigate } from '@/router';
import { Disc, DiscWord } from './table/Disc';
import { TableView } from './table/TableView';
import { UpdateBanner } from './UpdateBanner';

function openCreate() {
  navigate(connectionPath());
}

/** Home: one table on screen, the others in its margin. */
export function Dashboard() {
  const list = tunnels.value;
  const table = tableOnStage(list, selectedTable.value, playersOf);
  const running = table !== null && momentOf(table, playersOf(table)) !== 'ready';

  useEffect(() => watchSession(), []);

  // A table that is doing something stays on screen until the GM picks another.
  useEffect(() => {
    if (running) selectedTable.value = table.id;
  }, [running, table?.id]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'n' || event.metaKey || event.ctrlKey || event.altKey || event.defaultPrevented) return;
      const target = event.target as HTMLElement | null;
      if (target?.closest('input, textarea, select, [contenteditable], [role="dialog"]')) return;
      event.preventDefault();
      openCreate();
    };

    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  if (tunnelsLoading.value && list.length === 0) {
    return (
      <div class="flex justify-center py-24">
        <Spinner size="md" label={t('loading')} />
      </div>
    );
  }

  if (tunnelsError.value && list.length === 0) {
    return (
      <EmptyState
        title={t('panel_unreachable')}
        description={t('panel_unreachable_desc')}
        action={
          <Button variant="primary" onClick={() => retryTunnels()}>
            {t('retry')}
          </Button>
        }
      />
    );
  }

  return (
    <>
      <UpdateBanner />
      {table ? <TableView key={table.id} tunnel={table} /> : <FirstTable />}
    </>
  );
}

/** Nothing saved yet: the same composition, with creating as its one action. */
function FirstTable() {
  return (
    <section class="ftm-table" aria-labelledby="table-title">
      <div class="ftm-table__stage">
        <div class="ftm-table__name">
          <h1 id="table-title">{t('ready_empty_title')}</h1>
        </div>
        <Disc name="ftm" onPress={openCreate} label={t('new_connection')}>
          <DiscWord>{t('create')}</DiscWord>
        </Disc>
        <div class="ftm-table__side">
          <p class="ftm-table__say">{t('ready_empty_body')}</p>
        </div>
      </div>
    </section>
  );
}
