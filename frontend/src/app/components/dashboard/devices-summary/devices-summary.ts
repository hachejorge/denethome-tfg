import { Component, Input, OnChanges, SimpleChanges } from '@angular/core';
import { TranslatePipe, TranslateService } from '@ngx-translate/core';
import { BaseChartDirective } from 'ng2-charts';
import { ChartData, ChartOptions } from 'chart.js';
import { CommonModule } from '@angular/common';
import { DeviceSummary, DeviceType } from '@/app/models/device';
import { PluralTranslatePipe } from '@/app/pipes/plural-translate-pipe';
import { DeviceIconService } from '@/app/services/device-icon';
import { TooltipComponent } from '../../shared/tool-tip/tool-tip.component';

@Component({
  selector: 'app-devices-summary',
  standalone: true,
  imports: [CommonModule, TranslatePipe, BaseChartDirective, PluralTranslatePipe, TooltipComponent],
  template: `
    <div class="glass-card h-full">
      <div class="flex items-center gap-2">
        <i class="fa-solid fa-hard-drive text-xl"></i>
        <h1 class="text-2xl font-bold tracking-wide">
          {{ 'DASHBOARD.DEVICES' | translate }}
        </h1>
      </div>

      @if (!summary) {
        <div class="flex items-center justify-center py-12">
          <i class="fa-solid fa-spinner fa-spin text-4xl"></i>
        </div>
      } @else {
        <p class="mt-1 text-sm">
          {{ summary.Active }}/{{ summary.Total }}
          {{ 'DASHBOARD.DEVICES_ACTIVE' | translate }}
        </p>

        <div class="mt-4 flex flex-col sm:flex-row sm:items-center gap-4">
          <div class="w-full sm:w-48 sm:shrink-0 h-56">
            <canvas
              baseChart
              [data]="doughnutData"
              [options]="doughnutOptions"
              [plugins]="plugins"
              type="doughnut"
            ></canvas>
          </div>

          <div class="flex flex-col gap-2 flex-1 min-w-0">
            @if (summary.MostCommonType !== DeviceType.UNKWON.toString()) {
              <div class="over-glass-class flex items-center gap-3">
                <i class="{{ mostCommonTypeIcon() }} text-lg w-5 shrink-0 text-center"></i>
                <p class="text-sm min-w-0">
                  {{
                    summary.MostCommonTypeCount
                      | pluralTranslate: 'DASHBOARD.DEVICES_MOST_COMMON_TYPE'
                  }}
                  <span class="font-semibold">{{ summary.MostCommonType | titlecase }}</span>
                </p>
              </div>
            }

            <div class="over-glass-class flex items-center gap-3">
              <i class="fa-solid fa-shield-halved text-lg w-5 shrink-0 text-center"></i>
              <p class="text-sm min-w-0">
                {{ summary.LocalMACCount | pluralTranslate: 'DASHBOARD.DEVICES_LOCAL_MAC' }}
              </p>
              <app-tooltip translateKey="DASHBOARD.DEVICES_LOCAL_ADMIN_INFO">
                <i
                  class="fa-solid fa-circle-info text-sm w-5 shrink-0 text-center hover:cursor-pointer"
                ></i>
              </app-tooltip>
            </div>

            @if (summary.UnregisteredCount > 0) {
              <div class="over-glass-class flex items-center gap-3">
                <i class="fa-solid fa-circle-question text-lg w-5 shrink-0 text-center"></i>
                <p class="text-sm min-w-0">
                  {{ summary.UnregisteredCount | pluralTranslate: 'DASHBOARD.DEVICES_UNKNOWN' }}
                </p>
              </div>
            }

            <div class="over-glass-class flex items-center gap-3">
              <i class="fa-solid fa-industry text-lg w-5 shrink-0 text-center"></i>
              <p class="text-sm min-w-0">
                {{ summary.TopVendorCount | pluralTranslate: 'DASHBOARD.DEVICES_TOP_VENDOR' }}
                <span class="font-semibold">{{ summary.TopVendor }}</span>
              </p>
            </div>
          </div>
        </div>
      }
    </div>
  `,
})
export class DevicesSummary implements OnChanges {
  @Input() summary: DeviceSummary | null = null;

  DeviceType = DeviceType;

  constructor(
    private translate: TranslateService,
    private deviceIconService: DeviceIconService,
  ) {
    this.translate
      .stream(['DASHBOARD.DEVICES_ACTIVE_LABEL', 'DASHBOARD.DEVICES_INACTIVE_LABEL'])
      .subscribe((t) => {
        this.doughnutData = {
          ...this.doughnutData,
          labels: [t['DASHBOARD.DEVICES_ACTIVE_LABEL'], t['DASHBOARD.DEVICES_INACTIVE_LABEL']],
        };
      });
  }

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['summary'] && this.summary) {
      this.doughnutData = {
        ...this.doughnutData,
        datasets: [
          {
            ...this.doughnutData.datasets[0],
            data: [this.summary.Active, this.summary.Inactive],
          },
        ],
      };
    }
  }

  mostCommonTypeIcon(): string {
    return this.deviceIconService.getIcon(this.summary?.MostCommonType);
  }

  doughnutData: ChartData<'doughnut'> = {
    labels: ['Activos', 'Inactivos'],
    datasets: [
      {
        data: [0, 0],
        backgroundColor: ['rgb(8, 16, 71)', 'rgba(255,255,255,0.15)'],
        borderWidth: 0,
      },
    ],
  };

  doughnutOptions: ChartOptions<'doughnut'> = {
    responsive: true,
    maintainAspectRatio: false,
    animation: false,
    cutout: '72%',
    plugins: {
      legend: { position: 'bottom', labels: { color: 'white', font: { size: 12 }, padding: 16 } },
      tooltip: { enabled: true },
    },
  };

  centerTextPlugin = {
    id: 'centerText',
    beforeDraw: (chart: any) => {
      const { width, height, ctx } = chart;
      ctx.save();
      const cx = width / 2;
      const cy = height / 2 - 30;
      const line1 = `${this.summary?.Active ?? 0}/${this.summary?.Total ?? 0}`;
      const line2 = this.translate.instant('DASHBOARD.DEVICES_ACTIVE_LABEL');
      ctx.font = "bold 20px 'Amaranth', sans-serif"; // ← aquí
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillStyle = 'white';
      ctx.fillText(line1, cx, cy - 10);
      ctx.font = "13px 'Amaranth', sans-serif"; // ← y aquí
      ctx.fillText(line2, cx, cy + 12);
      ctx.restore();
    },
  };
  plugins = [this.centerTextPlugin];
}
