import { Component, EventEmitter, Input, OnChanges, Output } from '@angular/core';
import { Device, DeviceType } from '@/app/models/device';
import { CommonModule } from '@angular/common';
import { TranslateModule } from '@ngx-translate/core';
import { DeviceIconService } from '@/app/services/device-icon';
import { DeviceService } from '@/app/services/devices';
import { NotificationService } from '@/app/services/notifications';
import { TooltipComponent } from '../../shared/tool-tip/tool-tip.component';

@Component({
  selector: 'app-device-item',
  standalone: true,
  imports: [CommonModule, TranslateModule, TooltipComponent],
  template: `
    <div class="over-glass-class flex items-center justify-between gap-4 p-2">
      <!-- IZQUIERDA: icono + info -->
      <div class="flex items-center gap-4 text-md min-w-0">
        <!-- Icono (siempre visible) -->
        @if (device.known === false) {
          <app-tooltip translateKey="DEVICES.ITEM.UNKNOWN_TOOLTIP">
            <div
              class="h-10 w-10 shrink-0 rounded-md flex items-center justify-center bg-amber-400/50"
            >
              <i class="{{ defaultIcon }} text-xl text-white"></i>
            </div>
          </app-tooltip>
        } @else {
          <div
            class="h-10 w-10 shrink-0 rounded-md flex items-center justify-center"
            [ngClass]="isActive ? 'bg-(--primary-color)' : 'bg-gray-300/50'"
          >
            <i class="{{ defaultIcon }} text-xl text-white"></i>
          </div>
        }

        <!-- Nombre + IP (siempre visible) -->
        <div class="flex flex-col w-44 shrink-0">
          <div class="flex items-center gap-1">
            @if (device.known === false) {
              <i
                class="fa-solid fa-circle-check text-sm shrink-0 hover:cursor-pointer hover:text-(--primary-color) transition-colors duration-200"
                (click)="setKnown()"
                [title]="'DEVICES.ITEM.CHECK_KNOWN' | translate"
              ></i>
            }
            <span class="font-semibold italic truncate">
              {{ device.name || ('DEVICES.ITEM.UNKNOWN_DEVICE' | translate) }}
            </span>
          </div>
          <span class="truncate">
            <span class="bg-(--primary-semidark-color)">
              {{ 'DEVICES.ITEM.IP' | translate }}: {{ device.ip }}
            </span>
          </span>
        </div>

        <!-- MAC + Administración (oculto en móvil) -->
        <div class="hidden sm:flex flex-col w-44 shrink-0">
          <span class="truncate text-sm">
            {{
              (device.isUniversallyAdministred
                ? 'DEVICES.ITEM.ADMIN_UNIVERSAL'
                : 'DEVICES.ITEM.ADMIN_LOCAL'
              ) | translate
            }}
          </span>
          <span class="truncate">
            <span class="bg-(--primary-semidark-color)">
              {{ 'DEVICES.ITEM.MAC' | translate }}:
              {{ device.mac || ('DEVICES.ITEM.UNKNOWN_MAC' | translate) }}
            </span>
          </span>
        </div>

        <!-- Fabricante (oculto en móvil y tablet pequeña) -->
        <div class="hidden xl:flex flex-col w-44 shrink-0">
          <span class="text-sm">{{ 'DEVICES.ITEM.VENDOR' | translate }}:</span>
          <span class="truncate font-semibold">{{
            device.vendor || ('DEVICES.ITEM.UNKNOWN_VENDOR' | translate)
          }}</span>
        </div>

        <!-- Estado / fechas (oculto en móvil) -->
        <div class="hidden lg:flex flex-col w-44 shrink-0">
          @if (isActive) {
            <span class="flex items-center gap-1">
              <span class="flex items-end gap-0.5 h-5">
                <span class="bar bar-1 bg-(--primary-color)" style="height:6px"></span>
                <span class="bar bar-2 bg-(--primary-color)" style="height:14px"></span>
                <span class="bar bar-3 bg-(--primary-color)" style="height:8px"></span>
              </span>
              {{ 'DEVICES.ITEM.ACTIVE' | translate }}
            </span>
          } @else {
            <span class="truncate">
              {{ 'DEVICES.ITEM.LAST_SEEN' | translate }}: {{ formatDDMMAAAA(device.lastSaw) }}
            </span>
          }
          <span class="truncate">
            {{ 'DEVICES.ITEM.FIRST_SEEN' | translate }}: {{ formatDDMMAAAA(device.firstSaw) }}
          </span>
        </div>
      </div>

      <!-- DERECHA: acciones (siempre visibles) -->
      <div class="flex items-center gap-2 shrink-0">
        <!-- Edit -->
        <div
          class="bg-(--primary-semilight-color) h-10 w-10 rounded-md flex items-center justify-center hover:cursor-pointer hover:rounded-full"
          (click)="editClicked.emit(device)"
        >
          <i class="fa-solid fa-pen-to-square text-xl text-(--primary-color)"></i>
        </div>

        <!-- Delete -->
        <div
          class="bg-(--primary-semidark-color) h-10 w-10 rounded-md flex items-center justify-center hover:cursor-pointer hover:rounded-full"
          (click)="deleteClicked.emit(device)"
        >
          <i class="fa-solid fa-trash-can text-xl text-(--primary-light-color)"></i>
        </div>
      </div>
    </div>
  `,
  styleUrls: ['./device-item.css'],
})
export class DeviceItem implements OnChanges {
  @Input() device!: Device;
  @Output() editClicked = new EventEmitter<Device>();
  @Output() deleteClicked = new EventEmitter<Device>();
  @Output() knownChanged = new EventEmitter<string>();

  defaultIcon = 'fa-solid fa-hard-drive';
  isActive = false;

  constructor(
    private deviceIconService: DeviceIconService,
    private deviceService: DeviceService,
    private notificationService: NotificationService,
  ) {}

  ngOnChanges(): void {
    this.defaultIcon = this.deviceIconService.getIcon(this.device.type);
    this.setIsActive(this.device.lastSaw);
  }

  setIsActive(date: Date): void {
    this.isActive = this.isRecent(date);
  }

  setKnown(): void {
    this.deviceService.setKnown(this.device.mac).subscribe({
      next: () => {
        this.device.known = true;
        this.notificationService.show('DEVICES.UPDATE_SUCCESS', 'positive');
        this.knownChanged.emit(this.device.mac);
      },
      error: (err) => {
        console.error('Error updating device', err);
        this.notificationService.show('DEVICES.UPDATE_ERROR', 'negative');
      },
    });
  }

  isRecent(date: Date): boolean {
    const now = new Date();
    return now.getTime() - new Date(date).getTime() <= 60 * 1000;
  }

  formatDDMMAAAA(date: Date): string {
    const day = date.getDate().toString().padStart(2, '0');
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const year = date.getFullYear();
    return `${day}/${month}/${year}`;
  }
}
