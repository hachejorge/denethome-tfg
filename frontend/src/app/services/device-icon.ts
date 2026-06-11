import { Injectable } from '@angular/core';
import { DeviceType } from '@/app/models/device';

@Injectable({ providedIn: 'root' })
export class DeviceIconService {
  private readonly icons: Record<DeviceType, string> = {
    [DeviceType.UNKWON]: 'fa-solid fa-hard-drive',
    [DeviceType.SMARTPHONE]: 'fa-solid fa-mobile-screen-button',
    [DeviceType.TABLET]: 'fa-solid fa-tablet-screen-button',
    [DeviceType.LAPTOP]: 'fa-solid fa-laptop',
    [DeviceType.COMPUTER]: 'fa-solid fa-computer',
    [DeviceType.GAMING_CONSOLE]: 'fa-solid fa-gamepad',
    [DeviceType.IOT]: 'fa-brands fa-chromecast',
    [DeviceType.ROUTER]: 'fa-solid fa-wifi',
    [DeviceType.WIFI_EXTENDER]: 'fa-solid fa-wifi',
  };

  /** Acepta DeviceType directo o el string que viene del backend */
  getIcon(type: DeviceType | string | undefined | null): string {
    if (type == null) return this.icons[DeviceType.UNKWON];

    // Si ya es un número (DeviceType enum)
    if (typeof type === 'number') {
      return this.icons[type] ?? this.icons[DeviceType.UNKWON];
    }

    // Si es string (ej: "SMARTPHONE"), busca la clave en el enum
    const key = type as keyof typeof DeviceType;
    const enumValue = DeviceType[key];
    return enumValue != null
      ? (this.icons[enumValue] ?? this.icons[DeviceType.UNKWON])
      : this.icons[DeviceType.UNKWON];
  }
}
