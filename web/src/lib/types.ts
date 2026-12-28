export interface Tunnel {
  id: string;
  name: string;
  provider: string;
  port: number;
  state: string;
  publicUrl?: string;
  errorMessage?: string;
  expiresAt?: number;
  startedAt?: number;
  visitors?: number;
  activeSessions?: number;
  /** Another drawing for the same name; absent is the name's own. */
  engraving?: number;
}

export type TunnelState =
  | 'online'
  | 'starting'
  | 'connecting'
  | 'installing'
  | 'downloading'
  | 'need_installing'
  | 'stopping'
  | 'stopped'
  | 'offline'
  | 'timeout'
  | 'error';

export interface LogStream {
  close: () => void;
}
