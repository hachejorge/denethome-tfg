export enum DeviceType {
  UNKWON,
  SMARTPHONE,
  TABLET,
  LAPTOP,
  COMPUTER,
  GAMING_CONSOLE,
  IOT,
  ROUTER,
  WIFI_EXTENDER,
}

export interface Device {
  type: DeviceType;
  name?: string;
  ip: string;
  mac: string;
  isUniversallyAdministred: boolean;
  vendor: string;
  firstSaw: Date;
  lastSaw: Date;
  known: boolean;
}

export interface DeviceSummary {
  Total: number;
  Active: number;
  Inactive: number;
  MostCommonType: string;
  MostCommonTypeCount: number;
  LocalMACCount: number;
  UnregisteredCount: number;
  TopVendor: string;
  TopVendorCount: number;
}
