import { Injectable, NgZone, effect, inject, signal, untracked } from '@angular/core';
import { Observable, Subject, Subscription, filter, map, repeat, retry, timer } from 'rxjs';
import { WebSocketSubject, webSocket } from 'rxjs/webSocket';

import { wsUrl } from '../config/api.config';
import { SocketStatus, WsEvent, WsEventType } from '../models/realtime.model';
import { AuthService } from './auth.service';

const MAX_BACKOFF_MS = 30_000;

/** Payload type for a given event type (derived from the WsEvent union). */
type PayloadOf<T extends WsEventType> = Extract<WsEvent, { type: T }>['payload'];

/**
 * One WebSocket per logged-in user, built on RxJS `webSocket`.
 *
 * - Connects automatically when a token appears, disconnects on logout
 *   (an `effect` on AuthService.token).
 * - Reconnects with exponential backoff + jitter: 1s, 2s, 4s … 30s max,
 *   both after errors (retry) and after server-side closes (repeat).
 * - Remembers joined rooms / the watch flag and re-sends them after every
 *   (re)connect, because a new socket on the server starts with no state.
 * - Exposes typed event streams via on('CHAT_MESSAGE') etc.
 */
@Injectable({ providedIn: 'root' })
export class SocketService {
  private readonly auth = inject(AuthService);
  private readonly zone = inject(NgZone);

  readonly status = signal<SocketStatus>('disconnected');
  readonly attempt = signal(0);

  private socket$?: WebSocketSubject<WsEvent>;
  private sub?: Subscription;
  private readonly events$ = new Subject<WsEvent>();
  private readonly rooms = new Set<string>();
  private watching = false;

  constructor() {
    effect(() => {
      const token = this.auth.token();
      untracked(() => (token ? this.connect(token) : this.disconnect()));
    }, { allowSignalWrites: true });
  }

  /** Typed stream of one event type's payload, e.g. on('CHAT_MESSAGE'). */
  on<T extends WsEventType>(type: T): Observable<PayloadOf<T>> {
    return this.events$.pipe(
      filter((e) => e.type === type),
      map((e) => e.payload as PayloadOf<T>),
    );
  }

  /** Queue a frame. RxJS buffers it until the socket is open. */
  send(event: WsEvent): void {
    this.socket$?.next(event);
  }

  isConnected(): boolean {
    return this.status() === 'connected';
  }

  joinRoom(roomId: string): void {
    this.rooms.add(roomId);
    this.send({ type: 'JOIN_ROOM', payload: { roomId } });
  }

  leaveRoom(roomId: string): void {
    this.rooms.delete(roomId);
    this.send({ type: 'LEAVE_ROOM', payload: { roomId } });
  }

  watchLocations(enabled: boolean): void {
    this.watching = enabled;
    this.send({ type: 'WATCH_LOCATIONS', payload: { enabled } });
  }

  /** Force a fresh connection (e.g. app returned from background). */
  reconnect(): void {
    const token = this.auth.token();
    if (token && this.status() !== 'connected') {
      this.connect(token);
    }
  }

  private connect(token: string): void {
    this.disconnect();
    this.status.set('connecting');

    this.socket$ = webSocket<WsEvent>({
      url: `${wsUrl()}?token=${encodeURIComponent(token)}`,
      openObserver: {
        next: () =>
          this.zone.run(() => {
            this.status.set('connected');
            this.attempt.set(0);
            this.resubscribe();
          }),
      },
      closeObserver: {
        next: () => this.zone.run(() => this.socket$ && this.status.set('connecting')),
      },
    });

    const backoff = () => {
      const n = this.attempt() + 1;
      this.attempt.set(n);
      const ms = Math.min(MAX_BACKOFF_MS, 1000 * 2 ** (n - 1)) + Math.random() * 500;
      return timer(ms);
    };

    this.sub = this.socket$
      .pipe(
        retry({ delay: backoff }), // socket error / failed handshake
        repeat({ delay: backoff }), // clean close by the server
      )
      .subscribe((ev) => this.zone.run(() => this.events$.next(ev)));
  }

  private disconnect(): void {
    this.sub?.unsubscribe();
    const s = this.socket$;
    this.socket$ = undefined;
    s?.complete();
    this.status.set('disconnected');
    this.attempt.set(0);
    if (!this.auth.token()) {
      this.rooms.clear();
      this.watching = false;
    }
  }

  private resubscribe(): void {
    this.rooms.forEach((roomId) => this.send({ type: 'JOIN_ROOM', payload: { roomId } }));
    if (this.watching) {
      this.send({ type: 'WATCH_LOCATIONS', payload: { enabled: true } });
    }
  }
}
