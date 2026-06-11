import { Component, Input, ElementRef, HostListener, inject, signal } from '@angular/core';
import { TooltipService } from '@/app/services/tooltip';

@Component({
  selector: 'app-tooltip',
  standalone: true,
  template: `<span class="inline-flex items-center"><ng-content></ng-content></span>`,
})
export class TooltipComponent {
  @Input({ required: true }) translateKey!: string;

  private svc = inject(TooltipService);
  private el = inject(ElementRef);
  private pinned = signal(false);

  private readonly MARGIN = 8;
  private readonly TOOLTIP_H = 40;
  private readonly TOOLTIP_W = 200;

  @HostListener('mouseenter')
  onEnter() {
    const { top, left } = this.calcCoords();
    this.svc.show(this.translateKey, top, left);
  }

  @HostListener('mouseleave')
  onLeave() {
    if (!this.pinned()) this.svc.hide();
  }

  @HostListener('click')
  onClick() {
    if (this.pinned()) {
      this.pinned.set(false);
      this.svc.hide();
    } else {
      this.pinned.set(true);
      const { top, left } = this.calcCoords();
      this.svc.show(this.translateKey, top, left);
    }
  }

  // Cierra el pin si se hace click fuera
  @HostListener('document:click', ['$event'])
  onDocumentClick(event: MouseEvent) {
    if (this.pinned() && !this.el.nativeElement.contains(event.target)) {
      this.pinned.set(false);
      this.svc.hide();
    }
  }

  private calcCoords(): { top: number; left: number } {
    const rect: DOMRect = this.el.nativeElement.getBoundingClientRect();
    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const M = this.MARGIN;
    const TH = this.TOOLTIP_H;
    const TW = this.TOOLTIP_W;

    const centerX = rect.left + rect.width / 2 - TW / 2;
    const centerY = rect.top + rect.height / 2 - TH / 2;

    if (rect.bottom + TH + M < vh) return { top: rect.bottom + M, left: centerX };
    if (rect.top - TH - M > 0) return { top: rect.top - TH - M, left: centerX };
    if (rect.right + TW + M < vw) return { top: centerY, left: rect.right + M };
    return { top: centerY, left: rect.left - TW - M };
  }
}
