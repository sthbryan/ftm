import { Check } from '@phosphor-icons/react';
import { currentTheme, followSystem, isAutoTheme, setTheme } from '@/lib/stores/theme';
import { themeOptions } from '@/lib/data/themes';
import { t } from '@/lib/stores/i18n';
import { DitherSwatch } from './DitherBits';

export function ThemeGrid() {
  return (
    <div class="px-5 pb-4">
      <div class="mb-2.5 flex items-center justify-between gap-3">
        <p class="m-0 text-2xs text-text-muted">{t('match_system')}</p>
        <button
          type="button"
          class="sph-button"
          data-variant={isAutoTheme.value ? 'primary' : 'secondary'}
          data-size="sm"
          aria-pressed={isAutoTheme.value}
          onClick={followSystem}
        >
          {t('theme_match_system')}
        </button>
      </div>

      <div class="grid gap-2 sm:grid-cols-2">
        {themeOptions.map((option) => {
          const selected = currentTheme.value === option.id;

          return (
            <button
              key={option.id}
              type="button"
              class="relative flex cursor-pointer items-center gap-3 overflow-hidden rounded-[var(--sph-radius-sm)] border px-2.5 py-2 text-start transition-[background-color,border-color,transform] duration-150 active:scale-[0.97]"
              style={{
                borderColor: selected ? 'var(--sph-accent)' : 'var(--sph-border)',
                backgroundColor: selected ? 'var(--sph-accent-soft)' : 'transparent',
              }}
              aria-pressed={selected}
              onClick={() => setTheme(option.id)}
            >
              <span
                class="relative h-9 w-14 shrink-0 overflow-hidden rounded-[var(--sph-radius-xs)] border"
                style={{ borderColor: 'var(--sph-border)' }}
                aria-hidden="true"
              >
                <DitherSwatch
                  bg={option.bg}
                  surface={option.surface}
                  accent={option.accent}
                  className="absolute inset-0 h-full w-full"
                />
              </span>

              <span class="min-w-0 flex-1 truncate text-xs text-text">{option.label}</span>

              {selected && <Check size={13} className="shrink-0 text-primary" />}
            </button>
          );
        })}
      </div>
    </div>
  );
}
