import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map } from 'rxjs';
import { ThreatIntel, ThreatsSummary } from '@/app/models/threat';
import { environment } from '@/environments/environment';

interface ThreatApiResponse {
  ip: string;
  riskScore: number;
  domain?: string;
  country?: string;
  abuseScore?: number;
  totalReports?: number;
  reputation?: number;
  malicious?: number;
  suspicious?: number;
  harmless?: number;
  undetected?: number;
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

export interface ThreatsPage {
  data: ThreatIntel[];
  total: number;
  avgRisk: number;
  criticalCount: number;
  page: number;
  limit: number;
  totalPages: number;
}

@Injectable({ providedIn: 'root' })
export class ThreatService {
  private readonly baseUrl = `${environment.apiBase}/threats`;

  constructor(private http: HttpClient) {}

  getThreats(page = 1, limit = 30): Observable<ThreatsPage> {
    return this.http
      .get<{
        data: ThreatApiResponse[];
        total: number;
        avgRisk: number;
        criticalCount: number;
        page: number;
        limit: number;
        totalPages: number;
      }>(`${this.baseUrl}?page=${page}&limit=${limit}`)
      .pipe(
        map((res) => ({
          ...res,
          data: res.data.map(this.mapThreat),
        })),
      );
  }

  getThreatsSummary(): Observable<ThreatsSummary> {
    return this.http.get<ThreatsSummary>(`${this.baseUrl}/summary`);
  }

  private mapThreat(t: ThreatApiResponse): ThreatIntel {
    return {
      ip: t.ip,
      riskScore: t.riskScore,
      domain: t.domain || undefined,
      country: t.country || undefined,
      abuseScore: t.abuseScore,
      totalReports: t.totalReports,
      reputation: t.reputation,
      malicious: t.malicious,
      suspicious: t.suspicious,
      harmless: t.harmless,
      undetected: t.undetected,
      isTor: t.isTor,
      isBot: t.isBot,
      isExploitBot: t.isExploitBot,
      isProxy: t.isProxy,
      isSpamBot: t.isSpamBot,
      isSpider: t.isSpider,
      isSpyware: t.isSpyware,
      isMalware: t.isMalware,
      isVpn: t.isVpn,
      isHijacked: t.isHijacked,
    };
  }
}
