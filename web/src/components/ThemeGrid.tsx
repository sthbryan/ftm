import { RadioGroup } from '@sthlabs/sephiro-preact/radio-group';
import { SegmentedControl } from '@sthlabs/sephiro-preact/segmented-control';
import {
  FAMILIES,
  currentScheme,
  htmlAttributes,
  setThemeFamily,
  setThemeMode,
  themeFamily,
  themeMode,
  type Family,
  type Scheme,
} from '@/lib/stores/theme';
import { t } from '@/lib/stores/i18n';
import { selectedTable } from '@/lib/stores/ritual';
import { tunnels } from '@/lib/stores/tunnels';
import { rememberRevealOrigin, revealTheme } from '@/lib/themeReveal';
import { MiniEngraving } from './table/Engraving';

/**
 * A family as a seal: the table's own rings on the family's ground. The seal
 * carries the family's theme attributes, so every colour in it is read from
 * that family's theme sheet, never copied here.
 */
function Seal({ family, scheme, name }: { family: Family; scheme: Scheme; name: string }) {
  const { sephiroTheme, theme } = htmlAttributes(family, scheme);
  return (
    <span data-sephiro-theme={sephiroTheme} data-theme={theme} aria-hidden="true" class="ftm-seal">
      <MiniEngraving name={name} />
    </span>
  );
}

/** Auto follows the OS; Dark and Light force a variant of every family. */
export function ThemeModeControl() {
  return (
    <div class="shrink-0" onPointerDown={rememberRevealOrigin}>
      <SegmentedControl
        ariaLabel={t('theme_mode')}
        size="sm"
        options={[
          { value: 'system', label: t('theme_auto') },
          { value: 'dark', label: t('theme_dark') },
          { value: 'light', label: t('theme_light') },
        ]}
        value={themeMode.value}
        onValueChange={(mode: string) => revealTheme(() => setThemeMode(mode))}
      />
    </div>
  );
}

/** Every family in the variant on screen: dark seals in dark mode, light in light. */
export function ThemeGrid() {
  const scheme = currentScheme.value;
  const name = tunnels.value.find((tunnel) => tunnel.id === selectedTable.value)?.name ?? tunnels.value[0]?.name ?? 'ftm';
  const families = FAMILIES.map((family) => ({
    value: family.id,
    label: (
      <span class="ftm-theme-option">
        <Seal family={family.id} scheme={scheme} name={name} />
        {family.name}
      </span>
    ),
  }));

  return (
    <div onPointerDown={rememberRevealOrigin}>
      <RadioGroup
        name="theme-family"
        label={t('theme_family')}
        size="sm"
        orientation="horizontal"
        className="ftm-theme-families"
        options={families}
        value={themeFamily.value}
        onValueChange={(family: string) => revealTheme(() => setThemeFamily(family))}
      />
    </div>
  );
}
