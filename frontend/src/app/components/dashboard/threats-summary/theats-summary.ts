import { Component, Input, OnChanges, SimpleChanges } from '@angular/core';
import { TranslatePipe, TranslateService } from '@ngx-translate/core';
import { BaseChartDirective } from 'ng2-charts';
import { ChartData, ChartOptions } from 'chart.js';
import { CommonModule } from '@angular/common';
import { ThreatsSummary } from '@/app/models/threat';
import { FlagComponent } from '@/app/components/shared/flag/flag';

@Component({
  selector: 'app-threats-summary',
  standalone: true,
  imports: [CommonModule, TranslatePipe, BaseChartDirective, FlagComponent],
  template: `
    <div class="glass-card flex flex-col gap-4 h-full">
      <div class="flex items-center gap-2">
        <i class="fa-solid fa-shield-virus text-xl"></i>
        <h1 class="text-2xl font-bold tracking-wide">
          {{ 'THREATS.TITLE' | translate }}
        </h1>
      </div>

      @if (!summary) {
        <div class="flex items-center justify-center py-12">
          <i class="fa-solid fa-spinner fa-spin text-4xl"></i>
        </div>
      } @else {
        <div class="grid grid-cols-3 gap-2 text-sm max-w-lg w-full">
          <div class="over-glass-class flex items-center gap-2 p-2">
            <div class="bg-(--primary-semilight-color) rounded-md p-1.5 shrink-0">
              <i class="fa-solid fa-globe text-(--primary-dark-color)"></i>
            </div>
            <div class="flex flex-col min-w-0">
              <span class="font-bold text-xl leading-tight">{{ summary.totalIPs }}</span>
              <span class="opacity-90 text-xs truncate">{{
                'THREATS.STATS.TOTAL' | translate
              }}</span>
            </div>
          </div>

          <div class="over-glass-class flex items-center gap-2 p-2">
            <div class="rounded-md p-1.5 shrink-0" [style.background]="avgRiskColor">
              <i
                class="fa-solid fa-chart-simple"
                [ngClass]="summary.avgRisk > 20 ? 'text-white' : 'text-black'"
              ></i>
            </div>
            <div class="flex flex-col min-w-0">
              <span class="font-bold text-xl leading-tight">{{ summary.avgRisk }}%</span>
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
              <span class="font-bold text-xl leading-tight">{{ summary.criticalIPs }}</span>
              <span class="opacity-90 text-xs truncate">{{
                'THREATS.STATS.CRITICAL' | translate
              }}</span>
            </div>
          </div>
        </div>

        <div class="flex flex-col sm:flex-row gap-4">
          <div class="flex flex-col gap-2 sm:w-48 sm:shrink-0">
            <p class="text-sm font-semibold text-center tracking-wide uppercase">
              {{ 'THREATS.STATS.BY_RISK' | translate }}
            </p>
            <div class="h-44">
              <canvas baseChart [data]="pieData" [options]="pieOptions" type="pie"></canvas>
            </div>
            <div class="flex flex-col gap-1">
              @for (item of riskLevels; track item.key) {
                <div class="flex items-center gap-2">
                  <span
                    class="w-2.5 h-2.5 rounded-full shrink-0"
                    [style.background]="item.color"
                  ></span>
                  <span class="text-xs flex-1">{{ item.key | translate }}</span>
                  <span class="text-xs font-bold">{{ item.count }}</span>
                </div>
              }
            </div>
          </div>

          <div class="flex flex-col gap-4 flex-1 min-w-0">
            <div class="over-glass-class flex-1 min-w-0 flex flex-col gap-3">
              <div class="flex items-center gap-2 mb-2">
                <i class="fa-solid fa-earth-europe text-xs"></i>
                <span class="text-xs font-semibold uppercase tracking-wide">
                  {{ 'THREATS.STATS.TOP_DOMAINS' | translate }}
                </span>
              </div>
              <div class="flex flex-col gap-1">
                @for (d of summary.topDomains; track d.name) {
                  <div class="flex items-center gap-2">
                    <span class="text-sm flex-1 min-w-0 truncate underline">{{ d.name }}</span>
                    <div class="w-16 h-1.5 rounded-full bg-white/10 shrink-0">
                      <div
                        class="h-full rounded-full bg-(--primary-color)"
                        [style.width.%]="(d.count / summary.topDomains[0].count) * 100"
                      ></div>
                    </div>
                    <span class="text-xs font-bold w-4 text-right shrink-0">{{ d.count }}</span>
                  </div>
                }
              </div>
            </div>

            <div class="over-glass-class flex-1 min-w-0 flex flex-col gap-3">
              <div class="flex items-center gap-2 mb-2">
                <i class="fa-solid fa-flag text-xs"></i>
                <span class="text-xs font-semibold uppercase tracking-wide">
                  {{ 'THREATS.STATS.TOP_COUNTRIES' | translate }}
                </span>
              </div>
              <div class="flex flex-col gap-1">
                @for (c of summary.topCountries; track c.name) {
                  <div class="flex items-center gap-2">
                    <app-flag [countryCode]="c.name" [size]="14"></app-flag>
                    <span class="text-sm flex-1 min-w-0 truncate">{{ c.name }}</span>
                    <div class="w-16 h-1.5 rounded-full bg-white/10 shrink-0">
                      <div
                        class="h-full rounded-full bg-(--primary-color)"
                        [style.width.%]="(c.count / summary.topCountries[0].count) * 100"
                      ></div>
                    </div>
                    <span class="text-xs font-bold w-4 text-right shrink-0">{{ c.count }}</span>
                  </div>
                }
              </div>
            </div>
          </div>
        </div>
      }
    </div>
  `,
})
export class ThreatsSummaryComponent implements OnChanges {
  @Input() summary: ThreatsSummary | null = null;

  readonly riskColors = ['#A9BCD0', '#58A4B0', '#081047', '#373F51', '#1B1B1E'];
  readonly riskKeys = [
    'THREATS.RISK.LOW',
    'THREATS.RISK.SUSPICIOUS',
    'THREATS.RISK.MEDIUM',
    'THREATS.RISK.HIGH',
    'THREATS.RISK.CRITICAL',
  ];

  constructor(private translate: TranslateService) {}

  get riskLevels() {
    if (!this.summary) return [];
    const counts = [
      this.summary.riskDistribution.low,
      this.summary.riskDistribution.suspicious,
      this.summary.riskDistribution.medium,
      this.summary.riskDistribution.high,
      this.summary.riskDistribution.critical,
    ];
    return this.riskKeys.map((key, i) => ({ key, color: this.riskColors[i], count: counts[i] }));
  }

  get avgRiskColor(): string {
    const s = this.summary?.avgRisk ?? 0;
    if (s <= 20) return '#A9BCD0';
    if (s <= 40) return '#58A4B0';
    if (s <= 60) return '#081047';
    if (s <= 80) return '#373F51';
    return '#1B1B1E';
  }

  pieData: ChartData<'pie'> = {
    labels: this.riskKeys,
    datasets: [{ data: [0, 0, 0, 0, 0], backgroundColor: this.riskColors, borderWidth: 0 }],
  };

  pieOptions: ChartOptions<'pie'> = {
    responsive: true,
    maintainAspectRatio: false,
    animation: false,
    plugins: {
      legend: { display: false },
      tooltip: { callbacks: { label: (ctx) => ` ${ctx.label}: ${ctx.parsed} IPs` } },
    },
  };

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['summary'] && this.summary) {
      this.translate.get(this.riskKeys).subscribe((t) => {
        this.pieData = {
          labels: this.riskKeys.map((k) => t[k] ?? k),
          datasets: [
            {
              ...this.pieData.datasets[0],
              data: [
                this.summary!.riskDistribution.low,
                this.summary!.riskDistribution.suspicious,
                this.summary!.riskDistribution.medium,
                this.summary!.riskDistribution.high,
                this.summary!.riskDistribution.critical,
              ],
            },
          ],
        };
      });
    }
  }
}
