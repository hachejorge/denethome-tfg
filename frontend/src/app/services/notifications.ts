import { Injectable, signal } from '@angular/core';

export type NotificationType = 'positive' | 'negative' | 'neutral';

export interface Notification {
  id: number;
  message: string;
  type: NotificationType;
  duration: number; // ms
}

@Injectable({ providedIn: 'root' })
export class NotificationService {
  private _counter = 0;

  // Reactive stack of notifications (newest last → displayed newest-on-top via CSS)
  readonly notifications = signal<Notification[]>([]);

  show(message: string, type: NotificationType = 'neutral', duration = 4000): void {
    const id = ++this._counter;
    this.notifications.update((list) => [...list, { id, message, type, duration }]);

    setTimeout(() => this.dismiss(id), duration);
  }

  dismiss(id: number): void {
    this.notifications.update((list) => list.filter((n) => n.id !== id));
  }
}
