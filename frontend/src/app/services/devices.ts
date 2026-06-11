import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map } from 'rxjs';
import { Device, DeviceSummary, DeviceType } from '@/app/models/device';
import { environment } from '@/environments/environment';

interface DeviceApiResponse {
  MAC: string;
  IP: string;
  Vendor: string;
  FirstSeen: string;
  LastSeen: string;
  IsUniversallyAdministeredMac: boolean;
  Name: string;
  Type: string;
  IsKnown: boolean;
}

@Injectable({ providedIn: 'root' })
export class DeviceService {
  private readonly baseUrl = `${environment.apiBase}/devices`;

  constructor(private http: HttpClient) {}

  getDevices(): Observable<Device[]> {
    return this.http
      .get<DeviceApiResponse[]>(`${this.baseUrl}`)
      .pipe(map((items) => items.map(this.mapDevice)));
  }

  updateDevice(mac: string, name: string, type: string): Observable<void> {
    return this.http.put<void>(`${this.baseUrl}/${mac}`, { Name: name, Type: type });
  }

  setKnown(mac: string): Observable<void> {
    return this.http.put<void>(`${this.baseUrl}/${mac}`, { Known: true });
  }

  deleteDevice(mac: string): Observable<void> {
    return this.http.delete<void>(`${this.baseUrl}/${mac}`);
  }

  getDevicesSummary(): Observable<DeviceSummary> {
    return this.http.get<DeviceSummary>(`${this.baseUrl}/summary`);
  }

  private mapDevice(d: DeviceApiResponse): Device {
    return {
      mac: d.MAC,
      ip: d.IP,
      vendor: d.Vendor,
      name: d.Name || undefined,
      type: DeviceService.parseType(d.Type),
      isUniversallyAdministred: d.IsUniversallyAdministeredMac,
      firstSaw: new Date(d.FirstSeen),
      lastSaw: new Date(d.LastSeen),
      known: d.IsKnown || false,
    };
  }

  private static parseType(type: string): DeviceType {
    const map: Record<string, DeviceType> = {
      SMARTPHONE: DeviceType.SMARTPHONE,
      TABLET: DeviceType.TABLET,
      LAPTOP: DeviceType.LAPTOP,
      COMPUTER: DeviceType.COMPUTER,
      GAMING_CONSOLE: DeviceType.GAMING_CONSOLE,
      IOT: DeviceType.IOT,
      ROUTER: DeviceType.ROUTER,
      WIFI_EXTENDER: DeviceType.WIFI_EXTENDER,
    };
    return map[type?.toUpperCase()] ?? DeviceType.UNKWON;
  }
}
