export interface TrafficGroup {
  id: string; // ip o identificador
  bytes: number;
}

export interface TrafficSnapshot {
  timestamp: string; // "20:21"
  groups: TrafficGroup[];
}

export interface TrafficHistory {
  inbound: TrafficSnapshot[];
  outbound: TrafficSnapshot[];
}
