import { Component, Input, OnChanges } from '@angular/core';
import { TranslatePipe, TranslateService } from '@ngx-translate/core';
import { BaseChartDirective } from 'ng2-charts';
import { ChartData, ChartOptions } from 'chart.js';
import { CommonModule } from '@angular/common';
import { NetworkHealth } from '@/app/models/health';
import { TooltipComponent } from '../../shared/tool-tip/tool-tip.component';

const METRIC_KEY_MAP: Record<string, string> = {
  'DASHBOARD.HEALTH_METRIC_ACTIVE': 'ACTIVE',
  'DASHBOARD.HEALTH_METRIC_THREAT': 'THREAT',
  'DASHBOARD.HEALTH_METRIC_CRITICAL': 'CRITICAL',
  'DASHBOARD.HEALTH_METRIC_KNOWN': 'KNOWN',
  'DASHBOARD.HEALTH_METRIC_TRAFFIC': 'TRAFFIC',
};

function metricLevel(value: number): 'CRITICAL' | 'BAD' | 'SOFT' | 'OK' {
  if (value < 30) return 'CRITICAL';
  if (value < 50) return 'BAD';
  if (value < 70) return 'SOFT';
  return 'OK';
}

@Component({
  selector: 'app-health-stat',
  imports: [CommonModule, TranslatePipe, BaseChartDirective, TooltipComponent],
  template: `
    <div class="glass-card flex flex-col gap-3 h-full">
      <!-- Cabecera -->
      <div class="flex items-center gap-2">
        <i class="fa-solid fa-heart-pulse text-lg"></i>
        <h1 class="text-2xl font-bold">{{ 'DASHBOARD.HEALTH' | translate }}</h1>
        <app-tooltip translateKey="DASHBOARD.HEALTH_DESCRIPTION">
          <i
            class="fa-solid fa-circle-info text-sm w-5 shrink-0 text-center hover:cursor-pointer"
          ></i>
        </app-tooltip>
      </div>

      <!-- Barra de salud global -->
      <div class="flex flex-col gap-1">
        <p class="text-sm">
          {{ health?.overall ?? 0 }}{{ 'DASHBOARD.HEALTH_PERCENTAGE' | translate }}
        </p>
        <div class="w-full h-4 rounded-full bg-white/20 overflow-hidden">
          <div
            class="h-full rounded-full transition-all duration-700"
            [class]="barColor"
            [style.width.%]="health?.overall ?? 0"
          ></div>
        </div>
      </div>

      <!-- Mensaje de estado -->
      <div class="over-glass-class">
        <div class="flex items-center gap-3">
          <i [class]="'fa-solid ' + healthRange.icon + ' text-xl'"></i>
          <div class="flex flex-col gap-0.5">
            <p class="text-sm font-semibold">{{ healthRange.messageKey | translate }}</p>
            <p class="text-xs opacity-75">{{ statusDetail | translate }}</p>
          </div>
        </div>
      </div>

      <!-- Radar con las 5 métricas -->
      <div class="h-64">
        <canvas baseChart [data]="radarData" [options]="radarOptions" type="radar"></canvas>
      </div>
    </div>
  `,
})
export class HealthStat implements OnChanges {
  @Input() health: NetworkHealth | null = null;

  statusDetail = '';

  radarData: ChartData<'radar'> = {
    labels: [],
    datasets: [
      {
        data: [0, 0, 0, 0, 0],
        label: '',
        backgroundColor: 'rgba(169, 188, 208, 0.4)',
        borderColor: 'rgba(169, 188, 208, 0.8)',
        pointBackgroundColor: '#A9BCD0',
        pointBorderColor: '#A9BCD0',
        pointHoverBackgroundColor: '#fff',
        pointHoverBorderColor: '#fff',
      },
    ],
  };

  radarOptions: ChartOptions<'radar'> = {
    responsive: true,
    maintainAspectRatio: false,
    scales: {
      r: {
        min: 0,
        max: 100,
        ticks: {
          stepSize: 25,
          color: 'rgba(255,255,255,0.5)',
          backdropColor: 'transparent',
          font: { size: 11 },
        },
        grid: { color: 'rgba(255,255,255,0.3)' },
        angleLines: { color: 'rgba(255,255,255,0.3)' },
        pointLabels: { color: 'rgba(255,255,255,1)', font: { size: 12 } },
      },
    },
    plugins: { legend: { display: false } },
  };

  constructor(private translate: TranslateService) {}

  ngOnChanges(): void {
    if (!this.health) return;

    const keys = this.health.metrics.map((m) => m.labelKey);
    this.translate.get(keys).subscribe((translations) => {
      this.radarData = {
        labels: keys.map((k) => translations[k] ?? k),
        datasets: [
          {
            ...this.radarData.datasets[0],
            data: this.health!.metrics.map((m) => m.value),
          },
        ],
      };
    });

    this.statusDetail = this.buildDetailKey(this.health);
  }

  private buildDetailKey(health: NetworkHealth): string {
    const worst = [...health.metrics].sort((a, b) => a.value - b.value)[0];
    const level = metricLevel(worst.value);

    if (level === 'OK') return 'DASHBOARD.HEALTH_DETAIL.ALL_GOOD';

    const metricSuffix = METRIC_KEY_MAP[worst.labelKey] ?? 'ACTIVE';
    return `DASHBOARD.HEALTH_DETAIL.${metricSuffix}.${level}`;
  }

  get barColor(): string {
    const v = this.health?.overall ?? 0;
    if (v >= 80) return 'bg-[#58A4B0]';
    if (v >= 50) return 'bg-[#A9BCD0]';
    if (v >= 30) return 'bg-[#373F51]';
    return 'bg-red-700';
  }

  get healthRange(): { icon: string; messageKey: string } {
    const p = this.health?.overall ?? 0;
    if (p < 20) return { icon: 'fa-heart-crack', messageKey: 'DASHBOARD.HEALTH_MSG_CRITICAL' };
    if (p < 40) return { icon: 'fa-heart-pulse', messageKey: 'DASHBOARD.HEALTH_MSG_BAD' };
    if (p < 60)
      return { icon: 'fa-heart-circle-exclamation', messageKey: 'DASHBOARD.HEALTH_MSG_FAIR' };
    if (p < 80) return { icon: 'fa-heart-circle-bolt', messageKey: 'DASHBOARD.HEALTH_MSG_GOOD' };
    return { icon: 'fa-heart-circle-check', messageKey: 'DASHBOARD.HEALTH_MSG_PERFECT' };
  }
}
