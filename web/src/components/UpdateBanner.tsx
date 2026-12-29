import { useState } from 'preact/hooks';
import { Button } from '@sthlabs/sephiro-preact/button';
import { Card } from '@sthlabs/sephiro-preact/card';
import { Link } from '@sthlabs/sephiro-preact/link';
import { Notice } from '@sthlabs/sephiro-preact/notice';
import { ArrowCircleUp } from '@phosphor-icons/react';
import { applyUpdate, updateApplying, updateError, updateInfo } from '@/lib/stores/update';
import { t } from '@/lib/stores/i18n';
import { copyWithToast } from './table/shared';

const STORE = 'https://apps.microsoft.com/detail/9mxgz53r7xm9';

export function UpdateBanner() {
  const info = updateInfo.value;
  const applying = updateApplying.value;
  const error = updateError.value;
  // An update can wait for the next session: one banner shouldn't outstay it.
  const [dismissed, setDismissed] = useState(false);

  if (!info?.hasUpdate && !error) return null;
  if (dismissed && !error) return null;

  const selfUpdatable = info?.method === 'self';

  const hint =
    info?.method === 'store'
      ? t('update_manual_store')
      : info?.method === 'homebrew'
        ? t('update_manual_homebrew', { 0: info.command })
        : info?.method === 'download'
          ? t('update_manual_download')
          : '';

  return (
    <div class="flex shrink-0 flex-col gap-2">
      {info?.hasUpdate && (
        <Card className="ftm-banner">
          <div class="flex flex-wrap items-center gap-3">
          <span class="flex min-w-0 items-center gap-2">
            <ArrowCircleUp size={16} className="shrink-0 text-primary" />
            <span class="truncate text-xs font-medium text-text">
              {t('update_web_banner', { latest: info.latest })}
            </span>
          </span>

          {hint && <span class="min-w-0 truncate text-2xs text-text-muted">{hint}</span>}

          <div class="ml-auto flex shrink-0 items-center gap-2">
            <Link href={info.releaseUrl} variant="muted" external className="text-2xs">
              {t('update_web_notes')}
            </Link>

            <Button variant="quiet" size="sm" onClick={() => setDismissed(true)}>
              {t('update_later')}
            </Button>

            {applying ? (
              <span class="text-2xs text-text-muted">{t('update_web_restart')}</span>
            ) : selfUpdatable ? (
              <Button variant="primary" size="sm" onClick={() => void applyUpdate()}>
                {t('update_web_button')}
              </Button>
            ) : info.method === 'homebrew' ? (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => void copyWithToast(info.command, 'update_web_copied')}
              >
                {t('update_web_copy')}
              </Button>
            ) : (
              <Button
                variant="secondary"
                size="sm"
                onClick={() =>
                  window.open(info.method === 'store' ? STORE : info.releaseUrl, '_blank', 'noreferrer')
                }
              >
                {info.method === 'store' ? t('update_web_store') : t('update_web_download')}
              </Button>
            )}
          </div>
          </div>
        </Card>
      )}

      {error && <Notice variant="danger">{t('update_apply_failed', { 0: error })}</Notice>}
    </div>
  );
}
