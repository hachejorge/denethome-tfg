export interface NotificationSetting {
  Type: 'email' | 'telegram';
  Enabled: boolean;
  Key?: string;
  Value?: string;
}

export interface AlertSetting {
  Type: 'new_device' | 'ip_threat' | 'health_summary' | 'too_much_traffic';
  Enabled: boolean;
}

export interface Settings {
  NotificationSettings: NotificationSetting[];
  AlertSettings: AlertSetting[];
}
