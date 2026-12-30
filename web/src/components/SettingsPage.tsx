import { useEffect, useState } from 'preact/hooks';
import { Button } from '@sthlabs/sephiro-preact/button';
import { HoldButton } from '@sthlabs/sephiro-preact/hold-button';
import { SegmentedControl } from '@sthlabs/sephiro-preact/segmented-control';
import { Select } from '@sthlabs/sephiro-preact/select';
import { Spinner } from '@sthlabs/sephiro-preact/spinner';
import { Toggle } from '@sthlabs/sephiro-preact/toggle';
import { statusApi } from '@/lib/api';
import { MIN_RINGS } from '@/lib/engraving';
import { useMomentFocus } from '@/lib/hooks/useMomentFocus';
import { unlockSound } from '@/lib/sound';
import { availableLanguages, LANGUAGE_AUTO, setLanguage, t } from '@/lib/stores/i18n';
import {
  canUpdate,
  checkingProviders,
  installedProviders,
  loadInstalledProviders,
  updateProvider,
  type InstalledProvider,
} from '@/lib/stores/installed';
import {
  notificationsEnabled,
  requestNotificationPermission,
  soundEnabled,
} from '@/lib/stores/notification';
import { ringColour, ringMotion, setRingColour, setRingMotion } from '@/lib/stores/rings';
import { selectedTable } from '@/lib/stores/ritual';
import { loadSettings, settings, settingsLoaded, updateSettings } from '@/lib/stores/settings';
import { toast } from '@/lib/stores/toast';
import { clearAllTunnels, installProgress, tunnels } from '@/lib/stores/tunnels';
import { navigate } from '@/router';
import { Engraving } from './table/Engraving';
import { ThemeGrid, ThemeModeControl } from './ThemeGrid';

function Row({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children?: preact.ComponentChildren;
}) {
  return (
    <div class="ftm-row">
      <div>
        <p class="ftm-row__title">{title}</p>
        {description && <p class="ftm-row__note">{description}</p>}
      </div>
      {children}
    </div>
  );
}

function Section({
  title,
  action,
  children,
}: {
  title?: string;
  action?: preact.ComponentChildren;
  children: preact.ComponentChildren;
}) {
  return (
    <section>
      {title && (
        <header>
          <h2>{title}</h2>
          {action}
        </header>
      )}
      {children}
    </section>
  );
}

export function SettingsPage() {
  const [saving, setSaving] = useState(false);
  const [version, setVersion] = useState('');
  const title = useMomentFocus<HTMLHeadingElement>();

  useEffect(() => {
    void loadSettings().catch(() => undefined);
    void loadInstalledProviders();
    statusApi
      .get()
      .then((status) => setVersion(status.version))
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !event.defaultPrevented) navigate('/');
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const languageOptions = [
    { value: LANGUAGE_AUTO, label: t('lang_auto_native') },
    ...availableLanguages.value
      .filter((code) => code !== LANGUAGE_AUTO)
      .map((code) => ({ value: code, label: t(`lang_${code}`) })),
  ];

  async function toggleNotifications() {
    setSaving(true);
    try {
      if (notificationsEnabled.value) {
        await updateSettings({ notifications_enabled: 'rejected' });
        return;
      }
      await requestNotificationPermission();
      await loadSettings();
    } finally {
      setSaving(false);
    }
  }

  async function toggleSound() {
    setSaving(true);
    try {
      const next = !soundEnabled.value;
      await updateSettings({ notification_sound: next });
      if (next) unlockSound();
    } finally {
      setSaving(false);
    }
  }

  async function toggleAutostart() {
    setSaving(true);
    try {
      await updateSettings({ autostart_enabled: !settings.value.autostart_enabled });
    } catch (error) {
      const status = (error as { response?: Response }).response?.status;
      toast.error(status === 409 ? t('autostart_blocked') : t('autostart_failed'));
    } finally {
      setSaving(false);
    }
  }

  async function changeLanguage(value: string) {
    if (settings.value.language === value || saving) return;
    setSaving(true);
    try {
      await updateSettings({ language: value });
      await setLanguage(value);
    } finally {
      setSaving(false);
    }
  }

  async function resetConnections() {
    try {
      await clearAllTunnels();
      toast.success(t('connections_cleared'));
    } catch (error) {
      toast.error(t('reset_failed', { 0: (error as Error).message }));
    }
  }

  const count = tunnels.value.length;
  // The page wears the engraving of the table on screen, to try the rings on.
  const worn = tunnels.value.find((tunnel) => tunnel.id === selectedTable.value) ?? tunnels.value[0];

  return (
    <div class="ftm-settings">
      <aside>
        <h1 ref={title} tabIndex={-1}>
          {t('web_settings_title')}
        </h1>
        <div class="ftm-disc" aria-hidden="true">
          <Engraving name={worn?.name ?? 'ftm'} variant={worn?.engraving} look="session" players={MIN_RINGS - 2} />
        </div>
      </aside>

      {!settingsLoaded.value ? (
        <div class="flex justify-center py-10">
          <Spinner size="md" label={t('loading')} />
        </div>
      ) : (
        <div class="ftm-settings__groups">
          <Section title={t('theme_family')} action={<ThemeModeControl />}>
            <ThemeGrid />
          </Section>

          <Section title={t('rings_section')}>
            <Row title={t('rings_motion')}>
              <SegmentedControl
                ariaLabel={t('rings_motion')}
                size="sm"
                options={[
                  { value: 'always', label: t('rings_always') },
                  { value: 'changes', label: t('rings_changes') },
                  { value: 'never', label: t('rings_never') },
                ]}
                value={ringMotion.value}
                onValueChange={setRingMotion}
              />
            </Row>
            <Row title={t('rings_colour')}>
              <Toggle checked={ringColour.value} label={t('rings_colour')} onCheckedChange={setRingColour} />
            </Row>
          </Section>

          <Section title="ftm">
            <Row title={t('language_section')}>
              <Select
                className="ftm-language"
                ariaLabel={t('language_section')}
                size="sm"
                options={languageOptions}
                value={settings.value.language}
                onValueChange={(value) => void changeLanguage(value)}
              />
            </Row>
            <Row title={t('enable_notifications_web')} description={t('settings_notifications_desc')}>
              <Toggle
                checked={notificationsEnabled.value}
                disabled={saving}
                label={t('enable_notifications_web')}
                onCheckedChange={toggleNotifications}
              />
            </Row>
            <Row title={t('sound_effects')}>
              <Toggle
                checked={soundEnabled.value}
                disabled={saving}
                label={t('sound_effects')}
                onCheckedChange={toggleSound}
              />
            </Row>
            {settings.value.autostart_supported && (
              <Row title={t('autostart_login')}>
                <Toggle
                  checked={settings.value.autostart_enabled}
                  disabled={saving}
                  label={t('autostart_login')}
                  onCheckedChange={toggleAutostart}
                />
              </Row>
            )}
          </Section>

          {installedProviders.value && installedProviders.value.length > 0 && (
            <InstalledProviders providers={installedProviders.value} />
          )}

          <Section>
            {count > 0 && (
              <Row title={count === 1 ? t('reset_connections_one') : t('reset_connections', { 0: count })}>
                <HoldButton
                  variant="secondary"
                  className="ftm-hold"
                  holdLabel={t('keep_holding')}
                  confirmedLabel={t('deleted_all')}
                  hint={
                    count === 1 ? t('confirm_reset_body_one') : t('confirm_reset_body_other', { 0: count })
                  }
                  onConfirm={() => void resetConnections()}
                >
                  {t('hold_to_delete')}
                </HoldButton>
              </Row>
            )}
            {version && <p class="ftm-row__note">ftm v{version}</p>}
          </Section>
        </div>
      )}
    </div>
  );
}

function providerDescription(provider: InstalledProvider): string {
  if (!provider.installed) return t('provider_not_installed');
  if (provider.source === 'system') return t('provider_built_in');
  const parts = [provider.version || t('provider_installed')];
  if (provider.hasUpdate && provider.latest) parts.push(t('provider_latest', { 0: provider.latest }));
  return parts.join(', ');
}

function InstalledProviders({ providers }: { providers: InstalledProvider[] }) {
  const progress = installProgress.value;

  return (
    <Section
      title={t('installed_providers')}
      action={
        <Button
          variant="quiet"
          motion="none"
          className="ftm-action"
          loading={checkingProviders.value}
          onClick={() => void loadInstalledProviders(true)}
        >
          {t('providers_recheck')}
        </Button>
      }
    >
      {providers.map((provider) => {
        const percent = progress[provider.id]?.percent;
        const external = provider.source === 'path' && provider.hasUpdate;
        return (
          <Row
            key={provider.id}
            title={provider.name}
            description={
              external
                ? t('providers_external_hint', { 0: provider.name, 1: provider.path })
                : providerDescription(provider)
            }
          >
            {provider.updating ? (
              <Button variant="quiet" motion="none" className="ftm-action" disabled>
                {t('provider_updating')}
                {typeof percent === 'number' ? ` ${Math.round(percent)}%` : ''}
              </Button>
            ) : (
              canUpdate(provider) && (
                <Button
                  variant="quiet"
                  motion="none"
                  className="ftm-action"
                  aria-label={`${provider.source === 'none' ? t('provider_install') : t('provider_update')} ${provider.name}`}
                  onClick={() => void updateProvider(provider.id)}
                >
                  {provider.source === 'none' ? t('provider_install') : t('provider_update')}
                </Button>
              )
            )}
          </Row>
        );
      })}
    </Section>
  );
}
