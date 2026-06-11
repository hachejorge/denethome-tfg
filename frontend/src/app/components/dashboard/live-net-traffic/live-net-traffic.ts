import { Component, Input, OnChanges, SimpleChanges } from '@angular/core';
import { BaseChartDirective } from 'ng2-charts';
import { TranslatePipe } from '@ngx-translate/core';
import { ChartData, ChartOptions } from 'chart.js';
import { CommonModule } from '@angular/common';
import { TrafficHistory, TrafficSnapshot } from '@/app/models/traffic';

@Component({
  selector: 'app-live-bandwidth',
  standalone: true,
  imports: [CommonModule, TranslatePipe, BaseChartDirective],
  template: `
    <div class="glass-card flex flex-col gap-6 h-full">
      <div class="flex items-center gap-2">
        <i class="fa-solid fa-chart-column text-xl"></i>
        <h1 class="text-2xl font-bold tracking-wide">
          {{ 'DASHBOARD.NET_TOTAL_TRAFFIC' | translate }}
        </h1>
      </div>

      @if (!traffic || (!traffic.inbound.length && !traffic.outbound.length)) {
        <div class="flex items-center justify-center py-12">
          <i class="fa-solid fa-spinner fa-spin text-4xl"></i>
        </div>
      } @else {
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <div class="over-glass-class flex flex-col gap-3">
            <div class="flex items-center gap-2">
              <i class="fa-solid fa-arrow-down"></i>
              <span class="font-semibold uppercase tracking-wide text-sm">
                {{ 'DASHBOARD.NET_TOTAL_TRAFFIC_IN' | translate }}
              </span>
            </div>
            <div class="h-80">
              <canvas baseChart type="bar" [data]="inboundChart" [options]="chartOptions"></canvas>
            </div>
          </div>

          <div class="over-glass-class flex flex-col gap-3">
            <div class="flex items-center gap-2">
              <i class="fa-solid fa-arrow-up"></i>
              <span class="font-semibold uppercase tracking-wide text-sm">
                {{ 'DASHBOARD.NET_TOTAL_TRAFFIC_OUT' | translate }}
              </span>
            </div>
            <div class="h-80">
              <canvas baseChart type="bar" [data]="outboundChart" [options]="chartOptions"></canvas>
            </div>
          </div>
        </div>
      }
    </div>
  `,
})
export class LiveBandwidthComponent implements OnChanges {
  @Input() traffic: TrafficHistory | null = null;

  readonly colors = ['#A9BCD0', '#58A4B0', '#081047', '#373F51', '#1B1B1E'];

  inboundChart: ChartData<'bar'> = { labels: [], datasets: [] };
  outboundChart: ChartData<'bar'> = { labels: [], datasets: [] };

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['traffic'] && this.traffic) {
      this.inboundChart = this.buildChart(this.traffic.inbound);
      this.outboundChart = this.buildChart(this.traffic.outbound);
    }
  }

  chartOptions: ChartOptions<'bar'> = {
    responsive: true,
    maintainAspectRatio: false,
    animation: { duration: 400 },
    interaction: { mode: 'index', intersect: false },
    scales: {
      x: { stacked: true, ticks: { color: '#fff' }, grid: { color: 'rgba(255,255,255,0.05)' } },
      y: {
        stacked: true,
        ticks: { color: '#fff', callback: (value) => `${Number(value) / 1000} KB` },
        grid: { color: 'rgba(255,255,255,0.05)' },
      },
    },
    plugins: {
      legend: { labels: { color: '#fff' } },
      tooltip: {
        callbacks: {
          label: (ctx) => `${ctx.dataset.label}: ${this.formatBytes(ctx.parsed.y ?? 0)}`,
        },
      },
    },
  };

  private buildChart(snapshots: TrafficSnapshot[]): ChartData<'bar'> {
    const labels = snapshots.map((s) => s.timestamp);

    // Recoge todos los IDs únicos que aparecen en cualquier snapshot
    const allIds = new Set<string>();
    snapshots.forEach((snap) => snap.groups.forEach((g) => allIds.add(g.id)));

    // Para cada ID, construye un array de bytes alineado con los snapshots
    const datasets = [...allIds].map((id, i) => ({
      label: id === 'OTHERS' ? 'Otros' : id,
      data: snapshots.map((snap) => snap.groups.find((g) => g.id === id)?.bytes ?? 0),
      backgroundColor: this.colors[i % this.colors.length],
      borderRadius: 4,
      borderSkipped: false as const,
    }));

    return { labels, datasets };
  }

  private formatBytes(bytes: number): string {
    if (bytes >= 1_000_000) return `${(bytes / 1_000_000).toFixed(2)} MB`;
    if (bytes >= 1_000) return `${(bytes / 1_000).toFixed(2)} KB`;
    return `${bytes} B`;
  }
}
