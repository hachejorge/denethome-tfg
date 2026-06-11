// shared/tooltip/tooltip-host.component.ts
import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { TranslatePipe } from '@ngx-translate/core';
import { TooltipService } from '@/app/services/tooltip';

@Component({
  selector: 'app-tooltip-host',
  standalone: true,
  imports: [CommonModule, TranslatePipe],
  template: `
    @if (svc.state().visible) {
      <div class="tooltip-box" [style.top.px]="svc.state().top" [style.left.px]="svc.state().left">
        {{ svc.state().text | translate }}
      </div>
    }
  `,
  styles: [
    `
      .tooltip-box {
        position: fixed;
        z-index: 9999;
        background: rgba(8, 16, 71, 0.95);
        color: white;
        border: 1px solid rgba(255, 255, 255, 0.15);
        border-radius: 6px;
        padding: 6px 12px;
        font-size: 12px;
        width: max-content;
        max-width: 200px;
        white-space: normal;
        word-break: break-word;
        pointer-events: none;
        animation: fadeIn 0.12s ease;
      }

      @keyframes fadeIn {
        from {
          opacity: 0;
          transform: scale(0.95);
        }
        to {
          opacity: 1;
          transform: scale(1);
        }
      }
    `,
  ],
})
export class TooltipHostComponent {
  svc = inject(TooltipService);
}
