import { useEffect, useRef, useState } from 'preact/hooks';
import { Button } from '@sthlabs/sephiro-preact/button';
import { FieldMessage } from '@sthlabs/sephiro-preact/field-message';
import { HoldButton } from '@sthlabs/sephiro-preact/hold-button';
import { Input } from '@sthlabs/sephiro-preact/input';
import { RadioGroup } from '@sthlabs/sephiro-preact/radio-group';
import { Spinner } from '@sthlabs/sephiro-preact/spinner';
import { Textarea } from '@sthlabs/sephiro-preact/textarea';
import { nextVariant } from '@/lib/engraving';
import { checkFoundry, foundryPorts, worldOn, worldTitle } from '@/lib/stores/foundry';
import { t } from '@/lib/stores/i18n';
import { detectPort, providers } from '@/lib/stores/providers';
import { selectedTable } from '@/lib/stores/ritual';
import { toast } from '@/lib/stores/toast';
import {
  createTunnel,
  deleteTunnel,
  getTunnel,
  tunnels,
  tunnelsLoading,
  updateTunnel,
} from '@/lib/stores/tunnels';
import { navigate, type ConnectionRoute } from '@/router';
import { Disc, DiscWord } from './table/Disc';
import { Action } from './table/TableView';

const DEFAULT_PORT = 30000;
const NAME_MAX = 60;

function leave() {
  navigate('/');
}

/**
 * New and edit connection, one page for both. The mode comes from the route,
 * so there is nothing to reset on the way out and no other form to flash.
 */
export function ConnectionPage({ route }: { route: ConnectionRoute }) {
  const editId = route.mode === 'edit' ? route.id : null;
  const existing = editId ? tunnels.value.find((tunnel) => tunnel.id === editId) : undefined;

  if (editId && !existing) {
    if (tunnelsLoading.value) {
      return (
        <div class="flex justify-center py-24">
          <Spinner size="md" label={t('loading')} />
        </div>
      );
    }
    return <Missing />;
  }

  return <ConnectionForm key={editId ?? 'new'} editId={editId} />;
}

function Missing() {
  useEffect(() => navigate('/', { replace: true }), []);
  return null;
}

/**
 * Editing happens where the table is: its name becomes the field, the
 * engraving stays put and follows what is typed, and saving is the middle.
 */
function ConnectionForm({ editId }: { editId: string | null }) {
  const isEdit = editId !== null;
  const initial = editId ? getTunnel(editId) : undefined;

  const [name, setName] = useState(initial?.name ?? '');
  const [provider, setProvider] = useState(initial?.provider ?? 'cloudflared');
  const [port, setPort] = useState(String(initial?.port ?? DEFAULT_PORT));
  const [variant, setVariant] = useState(initial?.engraving ?? 0);
  const [submitting, setSubmitting] = useState(false);
  const [tried, setTried] = useState(false);
  const form = useRef<HTMLFormElement>(null);

  const field = (id: string) => form.current?.querySelector<HTMLInputElement | HTMLTextAreaElement>(`#${id}`);

  useEffect(() => {
    const element = field('conn-name');
    element?.focus({ preventScroll: true });
    element?.setSelectionRange(element.value.length, element.value.length);
  }, []);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      await checkFoundry();
      if (isEdit) return;
      const found = await detectPort().catch(() => null);
      // Keep 30000 when nothing answers: Foundry may open after this page.
      if (cancelled || !found) return;
      setPort(String(found));
      // Name it after the world that is running, so the GM types nothing.
      const world = worldOn(found);
      if (world?.active && world.world) {
        const title = worldTitle(world.world);
        setName((current) => current || title);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [isEdit]);

  useEffect(() => {
    const list = providers.value;
    if (list.length > 0 && !list.some((option) => option.id === provider)) setProvider(list[0].id);
  }, [providers.value]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !event.defaultPrevented) leave();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const portNumber = /^\d+$/.test(port) ? Number(port) : 0;
  const portValid = portNumber >= 1 && portNumber <= 65535;
  const nameMissing = !name.trim();
  const foundryAt = foundryPorts.value ?? [];
  const elsewhere = foundryAt.includes(portNumber) ? undefined : foundryAt[0];

  async function submit(event: Event) {
    event.preventDefault();
    if (submitting) return;
    setTried(true);
    if (nameMissing || !portValid) {
      field(nameMissing ? 'conn-name' : 'conn-port')?.focus();
      return;
    }

    setSubmitting(true);
    const data = { name: name.trim(), provider, localPort: portNumber, engraving: variant };
    try {
      if (editId) {
        await updateTunnel(editId, data);
        selectedTable.value = editId;
      } else {
        selectedTable.value = (await createTunnel(data)).id;
      }
      leave();
    } catch (error) {
      toast.error(
        t(isEdit ? 'connection_update_failed' : 'connection_create_failed', {
          error: (error as Error).message,
        }),
      );
      setSubmitting(false);
    }
  }

  async function remove() {
    if (!editId) return;
    try {
      await deleteTunnel(editId);
      toast.success(t('connection_deleted', { name: initial?.name ?? '' }));
      leave();
    } catch (error) {
      toast.error(t('connection_delete_failed', { error: (error as Error).message }));
    }
  }

  return (
    <form ref={form} class="ftm-table" noValidate aria-label={isEdit ? t('edit_connection') : t('new_connection')} onSubmit={submit}>
      <div class="ftm-table__stage">
        <div class="ftm-table__name">
          <label class="ftm-field-label" for="conn-name">
            {isEdit ? t('connection_name_label') : t('new_connection')}
          </label>
          <Textarea
            id="conn-name"
            className="ftm-name-field"
            rows={1}
            maxLength={NAME_MAX}
            value={name}
            invalid={tried && nameMissing}
            spellcheck={false}
            autoComplete="off"
            placeholder={t('connection_name_label')}
            onInput={(event) => setName((event.target as HTMLTextAreaElement).value.replace(/\n/g, ' '))}
            onKeyDown={(event) => {
              if (event.key !== 'Enter') return;
              event.preventDefault();
              form.current?.requestSubmit();
            }}
          />
          {tried && nameMissing && <FieldMessage variant="error">{t('name_required')}</FieldMessage>}

          <div class="ftm-port-field">
            <label for="conn-port">{t('port')}</label>
            <Input
              id="conn-port"
              value={port}
              inputMode="numeric"
              maxLength={5}
              autoComplete="off"
              invalid={!portValid}
              onInput={(event) => setPort((event.target as HTMLInputElement).value.trim())}
            />
          </div>
          {!portValid && <FieldMessage variant="error">{t('port_invalid')}</FieldMessage>}
          {elsewhere !== undefined && (
            <p class="ftm-port-hint">
              {t('foundry_elsewhere', { port: elsewhere })}
              <Button
                variant="quiet"
                motion="none"
                className="ftm-text-action"
                onClick={() => setPort(String(elsewhere))}
              >
                {t('foundry_use_port', { port: elsewhere })}
              </Button>
            </p>
          )}
          {isEdit && (
            <HoldButton
              variant="secondary"
              className="ftm-hold"
              holdLabel={t('keep_holding')}
              confirmedLabel={t('connection_deleted_short')}
              hint={t('confirm_delete_body', { 0: initial?.name ?? '' })}
              onConfirm={() => void remove()}
            >
              {t('hold_to_delete')}
            </HoldButton>
          )}
        </div>

        <Disc name={name} variant={variant} submit muted={nameMissing || submitting}>
          <DiscWord>{isEdit ? t('save') : t('create')}</DiscWord>
        </Disc>

        <RadioGroup
          name="provider"
          label={t('provider_label')}
          value={provider}
          options={providers.value.map((option) => ({
            value: option.id,
            label: option.name,
            description: t(`provider_note_${option.id}`),
          }))}
          onValueChange={setProvider}
          className="ftm-providers"
        />
      </div>

      <footer class="ftm-actions">
        <Action onClick={() => setVariant(nextVariant(variant))}>{t('another_engraving')}</Action>
      </footer>
    </form>
  );
}
