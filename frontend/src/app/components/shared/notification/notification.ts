import { Component, inject, computed, ChangeDetectionStrategy } from '@angular/core';
import { CommonModule } from '@angular/common';
import { TranslatePipe } from '@ngx-translate/core';
import { NotificationService, Notification } from '@/app/services/notifications';

@Component({
  selector: 'app-notifications',
  standalone: true,
  imports: [CommonModule, TranslatePipe],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="notifications-host" aria-live="polite" aria-atomic="false">
      @for (notif of reversed(); track notif.id; let i = $index) {
        <div
          class="toast toast--{{ notif.type }}"
          [style.--stack-offset.px]="i * 6"
          [style.z-index]="1000 - i"
          (click)="svc.dismiss(notif.id)"
          role="alert"
        >
          <i class="toast__icon {{ iconFor(notif.type) }}"></i>
          <span class="toast__message">{{ notif.message | translate }}</span>
          <button
            class="toast__close"
            (click)="$event.stopPropagation(); svc.dismiss(notif.id)"
            aria-label="Cerrar"
          >
            <i class="fa-solid fa-xmark"></i>
          </button>
        </div>
      }
    </div>
  `,
  styleUrls: ['./notification.css'],
})
export class NotificationsComponent {
  readonly svc = inject(NotificationService);

  readonly reversed = computed(() => [...this.svc.notifications()].reverse());

  iconFor(type: Notification['type']): string {
    switch (type) {
      case 'positive':
        return 'fa-solid fa-circle-check';
      case 'negative':
        return 'fa-solid fa-circle-exclamation';
      default:
        return 'fa-solid fa-circle-info';
    }
  }
}
