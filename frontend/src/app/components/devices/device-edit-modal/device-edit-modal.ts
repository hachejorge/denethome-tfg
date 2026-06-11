import { Component, Input, Output, EventEmitter, OnInit } from '@angular/core';
import { Device, DeviceType } from '@/app/models/device';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { TranslateModule } from '@ngx-translate/core';

@Component({
  selector: 'app-device-edit-modal',
  standalone: true,
  imports: [CommonModule, FormsModule, TranslateModule],
  template: `
    <!-- Backdrop -->
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm text-(--primary-dark-color)"
      (click)="onBackdropClick($event)"
    >
      <!-- Modal -->
      <div
        class="relative bg-white rounded-2xl shadow-2xl w-full max-w-md mx-4 p-6"
        (click)="$event.stopPropagation()"
      >
        <!-- Cerrar -->
        <button
          class="absolute top-4 right-4 h-8 w-8 rounded-full flex items-center justify-center hover:text-white hover:bg-(--primary-color) transition-colors hover:cursor-pointer"
          (click)="close.emit()"
        >
          <i class="fa-solid fa-xmark text-lg"></i>
        </button>

        <!-- Título -->
        <h2 class="text-2xl font-bold pr-8 mb-1">
          {{ 'DEVICES.EDIT.TITLE' | translate }}
          <span class="text-(--primary-color) italic underline">
            {{ device.name || ('DEVICES.ITEM.UNKNOWN_DEVICE' | translate) }}
          </span>
        </h2>

        <!-- IP + MAC -->
        <div class="flex gap-4 mb-2 text-lg">
          <span class="">
            {{ 'DEVICES.ITEM.IP' | translate }}:
            <span class="text-(--primary-color) font-medium">{{ device.ip }}</span>
          </span>
          <span class="">
            {{ 'DEVICES.ITEM.MAC' | translate }}:
            <span class="text-(--primary-color) font-medium">{{ device.mac }}</span>
          </span>
        </div>

        <!-- Separador -->
        <hr class="border-(--primary-color) mb-3" />

        <!-- Formulario -->
        <div class="flex flex-col gap-4">
          <!-- Nombre -->
          <div class="flex flex-col gap-1">
            <label class="text-md font-medium">
              {{ 'DEVICES.EDIT.NAME' | translate }}
            </label>
            <input
              type="text"
              [(ngModel)]="editName"
              [placeholder]="'DEVICES.ITEM.UNKNOWN_DEVICE' | translate"
              class="border-2 border-(--primary-semilight-color) rounded-lg px-3 py-2 text-lg outline-none focus:border-(--primary-color) focus:ring-1 focus:ring-(--primary-color) transition-colors"
            />
          </div>

          <!-- Tipo -->
          <div class="flex flex-col gap-1">
            <label class="text-md font-medium text-gray-500">
              {{ 'DEVICES.EDIT.TYPE' | translate }}
            </label>
            <select
              [(ngModel)]="editType"
              class="border-2 border-(--primary-semilight-color) rounded-lg px-3 py-2 text-lg outline-none focus:border-(--primary-color) focus:ring-1 focus:ring-(--primary-color) transition-colors bg-white"
            >
              @for (option of deviceTypeOptions; track option.value) {
                <option [value]="option.value">{{ option.label | translate }}</option>
              }
            </select>
          </div>
        </div>

        <!-- Acciones -->
        <div class="flex justify-end mt-6">
          <button
            class="flex items-center gap-2 bg-(--primary-semilight-color) text-white px-5 py-2 rounded-lg text-sm font-semibold 
            hover:bg-(--primary-color) hover:cursor-pointer hover:rounded-2xl active:scale-95 transition-all"
            (click)="onSave()"
          >
            <i class="fa-solid fa-floppy-disk"></i>
            {{ 'DEVICES.EDIT.SAVE' | translate }}
          </button>
        </div>
      </div>
    </div>
  `,
})
export class DeviceEditModal implements OnInit {
  @Input() device!: Device;
  @Output() close = new EventEmitter<void>();
  @Output() save = new EventEmitter<Partial<Device>>();

  editName = '';
  editType: DeviceType = DeviceType.UNKWON;

  readonly deviceTypeOptions: { value: DeviceType; label: string }[] = [
    { value: DeviceType.UNKWON, label: 'DEVICES.EDIT.TYPES.UNKNOWN' },
    { value: DeviceType.SMARTPHONE, label: 'DEVICES.EDIT.TYPES.SMARTPHONE' },
    { value: DeviceType.TABLET, label: 'DEVICES.EDIT.TYPES.TABLET' },
    { value: DeviceType.LAPTOP, label: 'DEVICES.EDIT.TYPES.LAPTOP' },
    { value: DeviceType.COMPUTER, label: 'DEVICES.EDIT.TYPES.COMPUTER' },
    { value: DeviceType.GAMING_CONSOLE, label: 'DEVICES.EDIT.TYPES.GAMING_CONSOLE' },
    { value: DeviceType.IOT, label: 'DEVICES.EDIT.TYPES.IOT' },
    { value: DeviceType.ROUTER, label: 'DEVICES.EDIT.TYPES.ROUTER' },
    { value: DeviceType.WIFI_EXTENDER, label: 'DEVICES.EDIT.TYPES.WIFI_EXTENDER' },
  ];

  ngOnInit(): void {
    this.editName = this.device.name ?? '';
    this.editType = this.device.type;
  }

  onSave(): void {
    this.save.emit({
      name: this.editName || undefined,
      type: this.editType,
    });
    this.close.emit();
  }

  onBackdropClick(event: MouseEvent): void {
    if (event.target === event.currentTarget) {
      this.close.emit();
    }
  }
}
