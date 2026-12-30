import type { ComponentChildren, ComponentProps } from 'preact';
import { Button } from '@sthlabs/sephiro-preact/button';
import { Engraving } from './Engraving';

type Rings = Omit<ComponentProps<typeof Engraving>, 'plate'>;

/**
 * The middle of every screen: the rings and, inside them, the one action or the
 * one fact that matters now. With `onPress` the whole disc is the button.
 */
export function Disc({
  children,
  onPress,
  label,
  submit = false,
  paper = false,
  muted = false,
  ...rings
}: Rings & {
  children: ComponentChildren;
  onPress?: () => void;
  /** Accessible name, when the words inside are not enough. */
  label?: string;
  submit?: boolean;
  /** Light ground under a QR. */
  paper?: boolean;
  muted?: boolean;
}) {
  const inside = (
    <>
      <Engraving {...rings} plate={paper ? 'paper' : onPress || submit ? 'button' : undefined} />
      <span class="ftm-disc__inside">{children}</span>
    </>
  );
  if (!onPress && !submit) return <div class="ftm-disc">{inside}</div>;
  return (
    <Button
      variant="quiet"
      motion="none"
      type={submit ? 'submit' : 'button'}
      className="ftm-disc"
      data-muted={muted ? '' : undefined}
      aria-label={label}
      onClick={onPress}
    >
      {inside}
    </Button>
  );
}

/** The word in the middle; long ones step down so they stay inside the rings. */
export function DiscWord({ children, muted = false }: { children: string; muted?: boolean }) {
  return (
    <span class="ftm-disc__word" data-long={children.length > 7 ? '' : undefined} data-muted={muted ? '' : undefined}>
      {children}
    </span>
  );
}

export function DiscCount({ value, unit }: { value: number; unit: string }) {
  return (
    <>
      <span key={value} class="ftm-disc__count">
        {value}
      </span>
      <span class="ftm-disc__unit">{unit}</span>
    </>
  );
}
