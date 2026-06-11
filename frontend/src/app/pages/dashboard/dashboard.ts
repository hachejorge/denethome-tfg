import { Component, OnInit, signal, computed, inject } from '@angular/core';
import { HealthStat } from '@/app/components/dashboard/health-stat/health-stat';
import { DevicesSummary } from '@/app/components/dashboard/devices-summary/devices-summary';
import { ThreatsSummaryComponent } from '@/app/components/dashboard/threats-summary/theats-summary';
import { LiveBandwidthComponent } from '@/app/components/dashboard/live-net-traffic/live-net-traffic';
import { DeviceService } from '@/app/services/devices';
import { ThreatService } from '@/app/services/threats';
import { NetTrafficService } from '@/app/services/net-traffic';
import { DeviceSummary } from '@/app/models/device';
import { ThreatsSummary } from '@/app/models/threat';
import { computeNetworkHealth, NetworkHealth } from '@/app/models/health';

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [HealthStat, DevicesSummary, ThreatsSummaryComponent, LiveBandwidthComponent],
  template: `
    <div class="flex gap-4 h-full">
      <div class="flex-1 overflow-y-auto min-h-0 pr-1">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <app-health-stat class="flex flex-col" [health]="health()" />
          <app-devices-summary class="flex flex-col" [summary]="devices()" />
          <app-threats-summary class="flex flex-col" [summary]="threats()" />
          <app-live-bandwidth class="flex flex-col" [traffic]="traffic()" />
        </div>
      </div>
    </div>
  `,
})
export class Dashboard implements OnInit {
  readonly devices = signal<DeviceSummary | null>(null);
  readonly threats = signal<ThreatsSummary | null>(null);

  readonly health = computed<NetworkHealth>(() =>
    computeNetworkHealth(this.devices(), this.threats(), this.traffic()),
  );

  threatService = inject(ThreatService);
  deviceService = inject(DeviceService);
  traficService = inject(NetTrafficService);
  readonly traffic = this.traficService.traffic;

  ngOnInit(): void {
    this.deviceService.getDevicesSummary().subscribe({
      next: (data) => this.devices.set(data),
      error: (e) => console.error('devices summary error', e),
    });

    this.threatService.getThreatsSummary().subscribe({
      next: (data) => this.threats.set(data),
      error: (e) => console.error('threats summary error', e),
    });
  }
}
