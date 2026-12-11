import { Component, DestroyRef, ElementRef, OnInit, computed, inject, signal, viewChild } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import { MatChipsModule } from '@angular/material/chips';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { finalize } from 'rxjs';

import { ApiService } from '../../core/services/api.service';
import { AuthService } from '../../core/services/auth.service';
import { SocketService } from '../../core/services/socket.service';
import { ChatMessage } from '../../core/models/realtime.model';

/**
 * Real-time chat:
 *  1. Rooms from GET /api/rooms
 *  2. Selecting a room: LEAVE old / JOIN new over the socket, history via REST
 *  3. Live CHAT_MESSAGE events append to the list (de-duplicated by id)
 *  4. Sending = CHAT_MESSAGE over the socket; the server saves then echoes it back
 */
@Component({
  selector: 'app-chat',
  standalone: true,
  imports: [DatePipe, FormsModule, MatCardModule, MatChipsModule, MatFormFieldModule, MatInputModule, MatButtonModule, MatIconModule, MatProgressBarModule],
  templateUrl: './chat.component.html',
  styleUrl: './chat.component.scss',
})
export class ChatComponent implements OnInit {
  private readonly api = inject(ApiService);
  private readonly socket = inject(SocketService);
  private readonly destroyRef = inject(DestroyRef);
  readonly auth = inject(AuthService);

  readonly rooms = signal<string[]>([]);
  readonly room = signal<string>('general');
  readonly messages = signal<ChatMessage[]>([]);
  readonly loading = signal(false);
  readonly error = signal<string | null>(null);
  readonly status = this.socket.status;
  readonly canSend = computed(() => this.status() === 'connected');

  readonly showNewRoom = signal(false);
  draft = '';
  newRoom = '';

  private readonly scroller = viewChild<ElementRef<HTMLElement>>('scroller');

  ngOnInit(): void {
    this.api.getRooms().subscribe({ next: (r) => this.rooms.set(r) });

    this.socket
      .on('CHAT_MESSAGE')
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((payload) => {
        const msg = payload as ChatMessage;
        if (msg.roomId !== this.room() || this.messages().some((m) => m.id === msg.id)) return;
        this.messages.update((list) => [...list, msg]);
        this.scrollToBottom();
      });

    this.socket
      .on('ERROR')
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((e) => this.error.set(e.message));

    this.selectRoom(this.room());
    this.destroyRef.onDestroy(() => this.socket.leaveRoom(this.room()));
  }

  selectRoom(roomId: string): void {
    const previous = this.room();
    if (previous !== roomId) this.socket.leaveRoom(previous);
    this.room.set(roomId);
    this.socket.joinRoom(roomId);
    this.messages.set([]);
    this.error.set(null);
    this.loading.set(true);
    this.api
      .getMessages(roomId)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (list) => {
          this.messages.set(list);
          this.scrollToBottom();
        },
        error: () => this.error.set('Could not load history'),
      });
  }

  addRoom(): void {
    const id = this.newRoom.trim().toLowerCase().replace(/[^a-z0-9_-]/g, '-').slice(0, 40);
    if (!id) return;
    if (!this.rooms().includes(id)) this.rooms.update((r) => [...r, id]);
    this.newRoom = '';
    this.showNewRoom.set(false);
    this.selectRoom(id);
  }

  send(): void {
    const content = this.draft.trim();
    if (!content || !this.canSend()) return;
    this.socket.send({ type: 'CHAT_MESSAGE', payload: { roomId: this.room(), content } });
    this.draft = '';
  }

  isMine(m: ChatMessage): boolean {
    return m.senderId === this.auth.user()?.id;
  }

  private scrollToBottom(): void {
    setTimeout(() => {
      const el = this.scroller()?.nativeElement;
      if (el) el.scrollTop = el.scrollHeight;
    });
  }
}
