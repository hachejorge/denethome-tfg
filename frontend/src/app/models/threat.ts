export interface ThreatIntel {
  // ── Común ─────────────────────────────────────────────
  ip: string;
  riskScore: number; // 0-100, calculado en backend
  domain?: string;
  country?: string;

  // ── AbuseIPDB ─────────────────────────────────────────
  abuseScore?: number; // 0-100
  totalReports?: number;

  // ── VirusTotal ────────────────────────────────────────
  reputation?: number;
  malicious?: number;
  suspicious?: number;
  harmless?: number;
  undetected?: number;

  // ── Neutrino ──────────────────────────────────────────
  isTor?: boolean;
  isBot?: boolean;
  isExploitBot?: boolean;
  isProxy?: boolean;
  isSpamBot?: boolean;
  isSpider?: boolean;
  isSpyware?: boolean;
  isMalware?: boolean;
  isVpn?: boolean;
  isHijacked?: boolean;
}

export interface ThreatsSummary {
  totalIPs: number;
  avgRisk: number;
  criticalIPs: number;

  riskDistribution: RiskDistribution;

  topDomains: RankedEntry[];
  topCountries: RankedEntry[];
}

export interface RiskDistribution {
  low: number;
  suspicious: number;
  medium: number;
  high: number;
  critical: number;
}

export interface RankedEntry {
  name: string;
  count: number;
}
