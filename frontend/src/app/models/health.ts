import { TrafficHistory } from '@/app/models/traffic';

export interface HealthMetric {
  labelKey: string;
  value: number;
  icon: string;
}

export interface NetworkHealth {
  overall: number;
  metrics: HealthMetric[];
}

export function computeNetworkHealth(
  devices: { Total: number; Active: number; UnregisteredCount: number } | null,
  threats: { avgRisk: number; criticalIPs: number; totalIPs: number } | null,
  traffic: TrafficHistory | null,
): NetworkHealth {
  // ── 1. Dispositivos activos ──────────────────────────────────────────
  const activeScore =
    devices && devices.Total > 0 ? Math.round((devices.Active / devices.Total) * 100) : 50;

  // ── 2. Salud frente a amenazas (inverso de avgRisk) ──────────────────
  const threatScore = threats ? Math.max(0, Math.round(100 - threats.avgRisk)) : 50;

  // ── 3. Ausencia de IPs críticas ──────────────────────────────────────
  const criticalScore =
    threats && threats.totalIPs > 0
      ? Math.max(0, Math.round(100 - (threats.criticalIPs / threats.totalIPs) * 100))
      : 50;

  // ── 4. Dispositivos identificados (inverso de desconocidos) ──────────
  const knownScore =
    devices && devices.Total > 0
      ? Math.max(0, Math.round(100 - (devices.UnregisteredCount / devices.Total) * 100))
      : 50;

  // ── 5. Equilibrio de tráfico inbound vs outbound + volumen ───────────
  let trafficScore = 50;
  if (traffic && traffic.inbound.length && traffic.outbound.length) {
    const sumBytes = (snaps: TrafficHistory['inbound']) =>
      snaps.reduce((acc, s) => acc + s.groups.reduce((a, g) => a + g.bytes, 0), 0);
    const inTotal = sumBytes(traffic.inbound);
    const outTotal = sumBytes(traffic.outbound);
    const total = inTotal + outTotal;
    if (total > 0) {
      // Equilibrio: ratio entre 0.5 (perfecto) y 1 (desbalanceado)
      const ratio = Math.max(inTotal, outTotal) / total;
      const balanceScore = Math.round((1 - (ratio - 0.5) * 2) * 100);

      // Volumen: escala logarítmica (1KB mínimo → 1GB máximo)
      const minBytes = 1024; // 1KB → score 0
      const maxBytes = 1024 * 1024 * 1024; // 1GB → score 100
      const volumeScore =
        total <= minBytes
          ? 0
          : Math.min(
              100,
              Math.round((Math.log(total / minBytes) / Math.log(maxBytes / minBytes)) * 100),
            );

      // Combinar: 60% volumen, 40% equilibrio
      trafficScore = Math.round(volumeScore * 0.6 + balanceScore * 0.4);
    }
  }

  const metrics: HealthMetric[] = [
    { labelKey: 'DASHBOARD.HEALTH_METRIC_ACTIVE', value: activeScore, icon: 'fa-network-wired' },
    { labelKey: 'DASHBOARD.HEALTH_METRIC_THREAT', value: threatScore, icon: 'fa-shield-halved' },
    {
      labelKey: 'DASHBOARD.HEALTH_METRIC_CRITICAL',
      value: criticalScore,
      icon: 'fa-triangle-exclamation',
    },
    { labelKey: 'DASHBOARD.HEALTH_METRIC_KNOWN', value: knownScore, icon: 'fa-fingerprint' },
    {
      labelKey: 'DASHBOARD.HEALTH_METRIC_TRAFFIC',
      value: trafficScore,
      icon: 'fa-arrows-left-right',
    },
  ];

  // Ponderación: amenazas e IPs críticas pesan más
  const weights = [0.15, 0.3, 0.25, 0.15, 0.15];
  const overall = Math.round(metrics.reduce((acc, m, i) => acc + m.value * weights[i], 0));

  return { overall, metrics };
}
