import { Component, inject, OnInit, signal } from '@angular/core';
import { TranslatePipe } from '@ngx-translate/core';
import { ThreatItem } from '@/app/components/threats/threat-item/threat-item';
import { ThreatIntel } from '@/app/models/threat';
import { ThreatService } from '@/app/services/threats';

@Component({
  selector: 'app-threats',
  standalone: true,
  imports: [TranslatePipe, ThreatItem],
  template: `
    <div class="flex gap-4 h-full min-h-0">
      <div class="glass-card w-full flex flex-col gap-2 min-h-0 overflow-hidden">
        <h1 class="text-2xl font-bold shrink-0">{{ 'THREATS.TITLE' | translate }}</h1>
        <div class="grid grid-cols-3 gap-2 shrink-0 text-sm max-w-lg w-full">
          <div class="over-glass-class flex items-center gap-2 p-2">
            <div class="bg-(--primary-semilight-color) rounded-md p-1.5 shrink-0">
              <i class="fa-solid fa-globe text-(--primary-dark-color)"></i>
            </div>
            <div class="flex flex-col min-w-0">
              <span class="font-bold text-xl leading-tight">{{ total() }}</span>
              <span class="opacity-90 text-xs truncate">{{
                'THREATS.STATS.TOTAL' | translate
              }}</span>
            </div>
          </div>

          <div class="over-glass-class flex items-center gap-2 p-2">
            <div class="rounded-md p-1.5 shrink-0" [style.background]="avgRiskColor">
              <i class="fa-solid fa-chart-simple text-(--primary-dark-color)"></i>
            </div>
            <div class="flex flex-col min-w-0">
              <span class="font-bold text-xl leading-tight">{{ avgRisk() }}%</span>
              <span class="opacity-90 text-xs truncate">{{
                'THREATS.STATS.AVG_RISK' | translate
              }}</span>
            </div>
          </div>

          <div class="over-glass-class flex items-center gap-2 p-2">
            <div class="bg-(--primary-semidark-color) rounded-md p-1.5 shrink-0">
              <i class="fa-solid fa-triangle-exclamation"></i>
            </div>
            <div class="flex flex-col min-w-0">
              <span class="font-bold text-xl leading-tight">{{ criticalCount() }}</span>
              <span class="opacity-90 text-xs truncate">{{
                'THREATS.STATS.CRITICAL' | translate
              }}</span>
            </div>
          </div>
        </div>
        <hr class="opacity-20" />

        <div class="flex flex-col gap-2 overflow-y-auto min-h-0 flex-1">
          @if (loading()) {
            <div class="flex items-center justify-center py-12">
              <i class="fa-solid fa-spinner fa-spin text-4xl text-(--primary-color)"></i>
            </div>
          } @else {
            @for (t of threats(); track t.ip) {
              <app-threat-item [threat]="t" />
            } @empty {
              <div class="flex items-center justify-center py-12 gap-2">
                <i class="fa-solid fa-circle-xmark"></i>
                {{ 'THREATS.EMPTY' | translate }}
              </div>
            }
          }
        </div>

        <!-- Paginación -->
        @if (totalPages() > 1) {
          <div class="flex items-center justify-center gap-1 shrink-0 text-sm pt-1">
            <button
              (click)="loadPage(1)"
              [disabled]="currentPage() === 1"
              class="px-2 py-1 rounded disabled:opacity-30 hover:bg-(--primary-semilight-color) transition-colors cursor-pointer"
            >
              <i class="fa-solid fa-angles-left"></i>
            </button>

            <button
              (click)="loadPage(currentPage() - 1)"
              [disabled]="currentPage() === 1"
              class="px-2 py-1 rounded disabled:opacity-30 hover:bg-(--primary-semilight-color) transition-colors cursor-pointer"
            >
              <i class="fa-solid fa-angle-left"></i>
            </button>

            @if (pages[0] > 1) {
              <span class="px-2 opacity-40">…</span>
            }

            @for (p of pages; track p) {
              <button
                (click)="loadPage(p)"
                [class]="
                  'px-3 py-1 rounded transition-colors cursor-pointer ' +
                  (p === currentPage()
                    ? 'bg-(--primary-color) font-semibold'
                    : 'hover:bg-(--primary-semilight-color)')
                "
              >
                {{ p }}
              </button>
            }

            @if (pages[pages.length - 1] < totalPages()) {
              <span class="px-2 opacity-40">…</span>
            }

            <button
              (click)="loadPage(currentPage() + 1)"
              [disabled]="currentPage() === totalPages()"
              class="px-2 py-1 rounded disabled:opacity-30 hover:bg-(--primary-semilight-color) transition-colors cursor-pointer"
            >
              <i class="fa-solid fa-angle-right"></i>
            </button>

            <button
              (click)="loadPage(totalPages())"
              [disabled]="currentPage() === totalPages()"
              class="px-2 py-1 rounded disabled:opacity-30 hover:bg-(--primary-semilight-color) transition-colors cursor-pointer"
            >
              <i class="fa-solid fa-angles-right"></i>
            </button>
          </div>
        }

        <hr class="opacity-20 mt-2" />
      </div>
    </div>
  `,
})
export class Threats implements OnInit {
  threats = signal<ThreatIntel[]>([]);
  loading = signal(true);

  currentPage = signal(1);
  totalPages = signal(1);
  total = signal(0);
  avgRisk = signal(0);
  criticalCount = signal(0);
  readonly limit = 30;

  threatService = inject(ThreatService);

  ngOnInit(): void {
    this.loadPage(1);
  }

  loadPage(page: number): void {
    this.loading.set(true);
    this.threatService.getThreats(page, this.limit).subscribe({
      next: (result) => {
        this.threats.set(result.data);
        this.currentPage.set(result.page);
        this.totalPages.set(result.totalPages);
        this.total.set(result.total);
        this.avgRisk.set(result.avgRisk);
        this.criticalCount.set(result.criticalCount);
        this.loading.set(false);
      },
      error: (err) => {
        console.error('Error cargando amenazas:', err);
        this.loading.set(false);
      },
    });
  }

  get avgRiskColor(): string {
    const s = this.avgRisk();
    if (s <= 20) return '#A9BCD0';
    if (s <= 40) return '#58A4B0';
    if (s <= 60) return '#081047';
    if (s <= 80) return '#373F51';
    return '#1B1B1E';
  }

  get pages(): number[] {
    const total = this.totalPages();
    const current = this.currentPage();
    const delta = 2;
    const range: number[] = [];

    for (let i = Math.max(1, current - delta); i <= Math.min(total, current + delta); i++) {
      range.push(i);
    }
    return range;
  }
}
