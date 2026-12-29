import type { ComponentChildren } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Link } from '@sthlabs/sephiro-preact/link';
import { Button } from '@sthlabs/sephiro-preact/button';
import { t } from '@/lib/stores/i18n';
import { cycleTheme } from '@/lib/stores/theme';
import { revealTheme } from '@/lib/themeReveal';
import { navigate, route } from '@/router';
import { FoundryBeacon } from '@/components/FoundryBeacon';
import { dragRegion } from '@/lib/desktop';

/**
 * One page, one header. The header stays put and only the page under it
 * scrolls; a hairline appears under the header once the page has moved. In the
 * desktop window the header is also the title bar: empty space drags the
 * window, and on macOS it leaves room for the traffic lights.
 */
export function Shell({ children }: { children: ComponentChildren }) {
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.shiftKey && event.key.toLowerCase() === 't') {
        event.preventDefault();
        revealTheme(cycleTheme);
      }
    };

    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const isHome = route.value === '/';
  const scroller = useRef<HTMLElement>(null);
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    scroller.current?.scrollTo({ top: 0 });
    setScrolled(false);
  }, [route.value]);

  return (
    <div class="ftm-shell bg-bg text-text">
      <header class="ftm-header" data-scrolled={scrolled ? '' : undefined} {...dragRegion()}>
        <div class="ftm-header__inner">
          <Link
            href="/"
            variant="subtle"
            className="ftm-brand"
            onClick={(event) => {
              event.preventDefault();
              navigate('/');
            }}
          >
            ftm
          </Link>
          <FoundryBeacon />
          <Button
            variant="quiet"
            motion="none"
            className="ftm-header__action"
            onClick={() => navigate(isHome ? '/settings' : '/')}
          >
            {isHome ? t('settings') : route.value === '/settings' ? t('go_back') : t('cancel')}
          </Button>
        </div>
      </header>

      <main
        ref={scroller}
        class="ftm-scroll"
        onScroll={(event) => setScrolled((event.currentTarget as HTMLElement).scrollTop > 2)}
      >
        <div class="ftm-content">{children}</div>
      </main>
    </div>
  );
}
