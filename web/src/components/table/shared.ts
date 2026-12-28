import { language, t } from '@/lib/stores/i18n';
import { toast } from '@/lib/stores/toast';
import QRCode from 'qrcode';
import { copyImage, copyText } from '@/lib/utils/clipboard';
import { inviteMessage } from '@/lib/ritual';
import type { Tunnel } from '@/lib/types';
import { tunnelsApi } from '@/lib/api';
import { isDesktop } from '@/lib/desktop';

/** Copies without a toast, for controls that say "Copied" themselves. */
export async function copyQuietly(text: string): Promise<boolean> {
  const ok = await copyText(text);
  if (!ok) toast.error(t('copy_failed'));
  return ok;
}

export async function copyWithToast(text: string, doneKey: string): Promise<boolean> {
  const ok = await copyQuietly(text);
  if (ok) toast.success(t(doneKey));
  return ok;
}

export function copyLink(tunnel: Tunnel): Promise<boolean> {
  return copyWithToast(tunnel.publicUrl ?? '', 'link_copied');
}

export function copyInvite(tunnel: Tunnel): Promise<boolean> {
  const text = inviteMessage(t('invite_message'), tunnel.name, tunnel.publicUrl ?? '');
  return copyWithToast(text, 'invite_copied');
}

/** Run a store action, surfacing its error as a toast. */
export async function attempt(action: () => Promise<unknown>): Promise<void> {
  try {
    await action();
  } catch (error) {
    toast.error((error as Error).message);
  }
}

export function displayUrl(url: string | undefined): string {
  return (url ?? '').replace(/^https?:\/\//, '');
}

/** Copies the link's QR as a PNG, large enough to paste into a chat or a slide. */
export async function copyQr(url: string): Promise<boolean> {
  const ok = await copyImage(async () => {
    const data = await QRCode.toDataURL(url, { width: 720, margin: 2 });
    return (await fetch(data)).blob();
  });
  if (ok) toast.success(t('qr_copied'));
  else toast.error(t('qr_copy_failed'));
  return ok;
}

/**
 * Opens the table's link the way a player sees it. In a browser that is a new
 * tab; the desktop window cannot open tabs, so the server opens the system
 * browser instead.
 */
export async function openLink(tunnel: Tunnel): Promise<void> {
  if (!tunnel.publicUrl) return;
  if (!isDesktop) {
    window.open(tunnel.publicUrl, '_blank', 'noopener,noreferrer');
    return;
  }
  try {
    await tunnelsApi.openLink(tunnel.id);
  } catch {
    toast.error(t('open_link_failed'));
  }
}

export function playersLabel(count: number): string {
  return count === 1 ? t('pip_player') : t('pip_players');
}

/** The clock time as this language writes it, and whether it falls at one o'clock. */
function timeOfDay(at: number): { time: string; one: boolean } {
  const time = new Date(at).toLocaleTimeString(language.value, { hour: 'numeric', minute: '2-digit' });
  // Spanish and Portuguese change the article there: "desde la 1:05".
  return { time, one: /^0?1\D/.test(time) };
}

export function sinceLabel(at: number): string {
  const { time, one } = timeOfDay(at);
  return one ? t('table_since_one', { time }) : t('table_since', { time });
}

export function untilLabel(at: number): string {
  const { time, one } = timeOfDay(at);
  return one ? t('table_until_one', { time }) : t('table_until', { time });
}
