import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable, map } from 'rxjs';
import { AlertSetting, NotificationSetting, Settings } from '@/app/models/settings';
import { environment } from '@/environments/environment';

@Injectable({ providedIn: 'root' })
export class SettingsService {
  private readonly baseUrl = `${environment.apiBase}/settings`;

  constructor(private http: HttpClient) {}

  getSettings(): Observable<Settings> {
    return this.http.get<any>(this.baseUrl).pipe(
      map((raw) => ({
        AlertSettings: raw.alertPreferences.map(
          (a: any): AlertSetting => ({
            Type: a.AlertType,
            Enabled: a.Enabled,
          }),
        ),
        NotificationSettings: raw.notificationPreferences.map(
          (n: any): NotificationSetting => ({
            Type: n.Type,
            Enabled: n.Enabled,
            Key: n.Key,
            Value: n.Value,
          }),
        ),
      })),
    );
  }

  updateSettings(settings: Settings): Observable<void> {
    const body = {
      alertPreferences: settings.AlertSettings.map((a) => ({
        AlertType: a.Type,
        Enabled: a.Enabled,
      })),
      notificationPreferences: settings.NotificationSettings.map((n) => ({
        Type: n.Type,
        Enabled: n.Enabled,
        Key: n.Key ?? '',
        Value: n.Value ?? '',
      })),
    };
    return this.http.put<void>(this.baseUrl, body);
  }
}
