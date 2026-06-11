import { DeviceItem } from '@/app/components/devices/device-item/device-item';
import { DeviceEditModal } from '@/app/components/devices/device-edit-modal/device-edit-modal';
import { Device, DeviceType } from '@/app/models/device';
import { DeviceDeleteModal } from '@/app/components/devices/device-delete-modal/device-delete-modal';

import { Component, inject, OnInit, signal } from '@angular/core';
import { TranslatePipe } from '@ngx-translate/core';
import { NgClass } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { DeviceService } from '@/app/services/devices';
import { NotificationService } from '@/app/services/notifications';

type DeviceStatus = 'all' | 'active' | 'inactive';
type AdminFilter = 'all' | 'local' | 'universal';
type KnownFilter = 'all' | 'known' | 'unknown';

@Component({
  selector: 'app-devices',
  standalone: true,
  imports: [TranslatePipe, NgClass, FormsModule, DeviceItem, DeviceEditModal, DeviceDeleteModal],
  template: `
    <div class="flex gap-4 h-full">
      <div class="glass-card w-full h-full flex flex-col gap-2">
        <h1 class="text-2xl font-bold">{{ 'DEVICES.TITLE' | translate }}</h1>

        <div class="flex items-end gap-2 flex-wrap">
          <!-- Select estado -->
          <div class="flex flex-col gap-1">
            <span class="text-xs opacity-60 pl-1">{{
              'DEVICES.FILTERS.LABELS.STATUS' | translate
            }}</span>
            <div class="relative">
              <select
                class="bg-(--primary-semilight-color) rounded-lg appearance-none pl-4 pr-8 py-2 text-sm cursor-pointer"
                [(ngModel)]="activeStatus"
              >
                @for (s of deviceStatuses; track s.value) {
                  <option [value]="s.value">{{ s.label | translate }}</option>
                }
              </select>
              <i
                class="fa-solid fa-chevron-down absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none text-xs"
              ></i>
            </div>
          </div>

          <!-- Select administración -->
          <div class="flex flex-col gap-1">
            <span class="text-xs opacity-60 pl-1">{{
              'DEVICES.FILTERS.LABELS.ADMIN' | translate
            }}</span>
            <div class="relative">
              <select
                class="bg-(--primary-semilight-color) rounded-lg appearance-none pl-4 pr-8 py-2 text-sm cursor-pointer"
                [(ngModel)]="activeAdmin"
              >
                @for (s of adminFilters; track s.value) {
                  <option [value]="s.value">{{ s.label | translate }}</option>
                }
              </select>
              <i
                class="fa-solid fa-chevron-down absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none text-xs"
              ></i>
            </div>
          </div>

          <!-- Select conocido -->
          <div class="flex flex-col gap-1">
            <span class="text-xs opacity-60 pl-1">{{
              'DEVICES.FILTERS.LABELS.KNOWN' | translate
            }}</span>
            <div class="relative">
              <select
                class="bg-(--primary-semilight-color) rounded-lg appearance-none pl-4 pr-8 py-2 text-sm cursor-pointer"
                [(ngModel)]="activeKnown"
              >
                @for (s of knownFilters; track s.value) {
                  <option [value]="s.value">{{ s.label | translate }}</option>
                }
              </select>
              <i
                class="fa-solid fa-chevron-down absolute right-3 top-1/2 -translate-y-1/2 pointer-events-none text-xs"
              ></i>
            </div>
          </div>

          <!-- Botón reset -->
          <button
            (click)="resetFilters()"
            [ngClass]="
              hasActiveFilters()
                ? 'opacity-100 hover:brightness-110 cursor-pointer'
                : 'opacity-30 cursor-not-allowed'
            "
            class="bg-(--primary-semilight-color) rounded-lg flex items-center gap-2 px-4 py-2 text-sm transition-all duration-150 ml-auto"
            [disabled]="!hasActiveFilters()"
          >
            <i class="fa-solid fa-filter-circle-xmark"></i>
            {{ 'DEVICES.FILTERS.RESET' | translate }}
          </button>
        </div>

        <hr class="opacity-20" />
        <div class="flex flex-col gap-2 overflow-y-auto min-h-0 flex-1">
          @if (loading()) {
            <div class="flex items-center justify-center py-12">
              <i class="fa-solid fa-spinner fa-spin text-4xl text-(--primary-color)"></i>
            </div>
          } @else {
            @for (d of filteredDevices; track d.mac) {
              <app-device-item
                [device]="d"
                (editClicked)="onEditDevice($event)"
                (deleteClicked)="onDeleteDevice($event)"
                (knownChanged)="onKnownChanged($event)"
              />
            } @empty {
              <div class="flex items-center justify-center py-12 gap-2">
                <i class="fa-solid fa-circle-xmark"></i>
                {{ 'DEVICES.EMPTY' | translate }}
              </div>
            }
          }
        </div>

        <hr class="opacity-20 mt-2" />
      </div>
    </div>

    @if (showEditModal && selectedDevice) {
      <app-device-edit-modal
        [device]="selectedDevice"
        (close)="showEditModal = false"
        (save)="onDeviceSave($event)"
      />
    }

    @if (showDeleteModal && selectedDevice) {
      <app-device-delete-modal
        [device]="selectedDevice"
        (close)="showDeleteModal = false"
        (delete)="onDeviceDelete()"
      />
    }
  `,
})
export class Devices implements OnInit {
  showEditModal = false;
  showDeleteModal = false;
  selectedDevice: Device | null = null;

  devices = signal<Device[]>([]);
  loading = signal(true);

  deviceService = inject(DeviceService);
  notificationService = inject(NotificationService);

  ngOnInit(): void {
    this.deviceService.getDevices().subscribe({
      next: (devices) => {
        this.devices.set(this.sortDevices(devices));
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  // Ordena: activos primero, luego por IP numéricamente
  private sortDevices(devices: Device[]): Device[] {
    return [...devices].sort((a, b) => {
      const aActive = this.isRecent(a.lastSaw);
      const bActive = this.isRecent(b.lastSaw);

      if (aActive !== bActive) return aActive ? -1 : 1;

      return this.compareIPs(a.ip, b.ip);
    });
  }

  private isRecent(date: Date): boolean {
    return new Date().getTime() - new Date(date).getTime() <= 60 * 1000;
  }

  private compareIPs(a: string, b: string): number {
    const toNum = (ip: string) => ip.split('.').map(Number);
    const [a1, a2, a3, a4] = toNum(a);
    const [b1, b2, b3, b4] = toNum(b);
    return a1 - b1 || a2 - b2 || a3 - b3 || a4 - b4;
  }

  get filteredDevices(): Device[] {
    return this.devices().filter((d) => {
      if (this.activeStatus !== 'all') {
        const active = this.isRecent(d.lastSaw);
        if (this.activeStatus === 'active' && !active) return false;
        if (this.activeStatus === 'inactive' && active) return false;
      }

      if (this.activeAdmin !== 'all') {
        if (this.activeAdmin === 'local' && d.isUniversallyAdministred) return false;
        if (this.activeAdmin === 'universal' && !d.isUniversallyAdministred) return false;
      }

      if (this.activeKnown !== 'all') {
        if (this.activeKnown === 'known' && !d.known) return false;
        if (this.activeKnown === 'unknown' && d.known) return false;
      }

      return true;
    });
  }

  activeStatus: DeviceStatus = 'all';
  activeAdmin: AdminFilter = 'all';
  activeKnown: KnownFilter = 'all';

  deviceStatuses: { value: DeviceStatus; label: string }[] = [
    { value: 'all', label: 'DEVICES.FILTERS.ALL' },
    { value: 'active', label: 'DEVICES.FILTERS.STATUS.ACTIVE' },
    { value: 'inactive', label: 'DEVICES.FILTERS.STATUS.INACTIVE' },
  ];

  adminFilters: { value: AdminFilter; label: string }[] = [
    { value: 'all', label: 'DEVICES.FILTERS.ALL' },
    { value: 'local', label: 'DEVICES.FILTERS.ADMIN.LOCAL' },
    { value: 'universal', label: 'DEVICES.FILTERS.ADMIN.UNIVERSAL' },
  ];

  knownFilters: { value: KnownFilter; label: string }[] = [
    { value: 'all', label: 'DEVICES.FILTERS.ALL' },
    { value: 'known', label: 'DEVICES.FILTERS.KNOWN.KNOWN' },
    { value: 'unknown', label: 'DEVICES.FILTERS.KNOWN.UNKNOWN' },
  ];

  hasActiveFilters(): boolean {
    return this.activeStatus !== 'all' || this.activeAdmin !== 'all' || this.activeKnown !== 'all';
  }

  resetFilters() {
    if (!this.hasActiveFilters()) return;
    this.activeStatus = 'all';
    this.activeAdmin = 'all';
    this.activeKnown = 'all';
  }

  onEditDevice(device: Device): void {
    this.selectedDevice = device;
    this.showEditModal = true;
  }

  onDeleteDevice(device: Device): void {
    this.selectedDevice = device;
    this.showDeleteModal = true;
  }

  onDeviceSave(changes: Partial<Device>): void {
    if (!this.selectedDevice) return;

    const mac = this.selectedDevice.mac;
    const name = changes.name ?? this.selectedDevice.name ?? '';
    const type = DeviceType[changes.type ?? this.selectedDevice.type];

    this.deviceService.updateDevice(mac, name, type).subscribe({
      next: () => {
        this.devices.update((list) => list.map((d) => (d.mac === mac ? { ...d, ...changes } : d)));
        this.selectedDevice = null;
        this.showEditModal = false;
        this.notificationService.show('DEVICES.UPDATE_SUCCESS', 'positive');
      },
      error: (err) => {
        console.error('Error updating device', err);
        this.notificationService.show('DEVICES.UPDATE_ERROR', 'negative');
      },
    });
  }

  onDeviceDelete(): void {
    if (!this.selectedDevice) return;

    const mac = this.selectedDevice.mac;

    this.deviceService.deleteDevice(this.selectedDevice.mac).subscribe({
      next: () => {
        this.devices.update((list) => list.filter((d) => d.mac !== mac));
        this.selectedDevice = null;
        this.showDeleteModal = false;
        this.notificationService.show('DEVICES.DELETE_SUCCESS', 'positive');
      },
      error: (err) => {
        console.error('Error deleting device', err);
        this.notificationService.show('DEVICES.DELETE_ERROR', 'negative');
      },
    });
  }

  onKnownChanged(mac: string): void {
    this.devices.update((list) => list.map((d) => (d.mac === mac ? { ...d, known: true } : d)));
  }
}
