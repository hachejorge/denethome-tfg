import { Component, Input, Output, EventEmitter, OnInit, signal } from '@angular/core';
import { Device, DeviceType } from '@/app/models/device';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { TranslateModule } from '@ngx-translate/core';

@Component({
  selector: 'app-device-delete-modal',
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
          {{ 'DEVICES.DELETE.TITLE' | translate }}
          <span class="text-(--primary-color) italic underline">
            {{ device.name || ('DEVICES.ITEM.UNKNOWN_DEVICE' | translate) }}?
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

        <span>{{ 'DEVICES.DELETE.DESCRIPTION' | translate }}</span>

        <!-- Acciones -->
        <div class="flex justify-end mt-6">
          <button
            class="flex items-center gap-2 bg-(--primary-semilight-color) text-white px-5 py-2 rounded-lg text-sm font-semibold 
            hover:bg-(--primary-color) hover:cursor-pointer hover:rounded-2xl active:scale-95 transition-all"
            (click)="onDelete()"
          >
            <i class="fa-solid fa-trash-can"></i>
            {{ 'DEVICES.DELETE.DELETE' | translate }}
          </button>
        </div>
      </div>
    </div>
  `,
})
export class DeviceDeleteModal {
  @Input() device!: Device;
  @Output() close = new EventEmitter<void>();
  @Output() delete = new EventEmitter<void>();

  editName = '';
  editType: DeviceType = DeviceType.UNKWON;

  onDelete(): void {
    this.delete.emit();
    this.close.emit();
  }

  onBackdropClick(event: MouseEvent): void {
    if (event.target === event.currentTarget) {
      this.close.emit();
    }
  }
}
